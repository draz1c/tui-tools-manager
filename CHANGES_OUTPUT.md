# Proposed Changes to main.go

This document outlines the proposed changes to `main.go` to implement improved error handling and a loading indicator for non-interactive tool execution.

## 1. Add `stateLoading` to `appState` enum

Add a new state to represent when a non-interactive tool is currently executing.

```diff
--- a/main.go
+++ b/main.go
@@ -107,6 +107,7 @@
 type appState int
 
 const (
-	stateBrowsing appState = iota
-	stateOutput
+	stateBrowsing appState = iota // Browsing the list of tools
+	stateOutput                   // Viewing the output of a non-interactive tool
+	stateLoading                  // A non-interactive tool is currently executing
 )
```

## 2. Update `model` struct

Add fields to the `model` to support displaying error messages and managing the loading spinner.

```diff
--- a/main.go
+++ b/main.go
@@ -147,6 +147,8 @@
 	searchPlaceholder string
 	list              list.Model
 	viewport          viewport.Model
+	spinner           spinner.Model
+	err               error // Stores errors from tool execution
 }
```

## 3. Initialize spinner in `initialModel`

Initialize the spinner in the `initialModel` function.

```diff
--- a/main.go
+++ b/main.go
@@ -182,6 +184,7 @@
 		searchPlaceholder: "Search...",
 		list:              l,
 		viewport:          vp,
+		spinner:           spinner.New(),
 	}
 }
```

## 4. Modify `Update` method for loading state and error handling

-   Transition to `stateLoading` when a non-interactive tool starts.
-   Handle `toolOutputMsg` to check for errors and update the model accordingly.
-   Start the spinner when entering `stateLoading`.
-   Stop the spinner when exiting `stateLoading`.

```diff
--- a/main.go
+++ b/main.go
@@ -194,6 +194,11 @@
 			m.viewport.SetYOffset(0) // Reset scroll position when new output arrives
 			m.appState = stateOutput
 			return m, nil
+		case errMsg:
+			m.appState = stateOutput
+			m.err = msg
+			m.viewport.SetContent(m.err.Error()) // Display error in viewport
+			return m, cmd.Quit
 		case tea.KeyMsg:
 			switch msg.String() {
 			case "q", "esc":
@@ -213,6 +218,9 @@
 					return m, tea.Batch(cmd, tea.EnterAltScreen)
 				}
 				m.appState = stateLoading
+				// Start the spinner when a non-interactive tool is launched
+				m.spinner.Spinner = spinner.Dot
+				return m, tea.Batch(m.spinner.Tick, captureOutput(selectedTool))
 			}
 		}
 	case stateOutput:
@@ -233,7 +241,10 @@
 				// Exit the output view and return to browsing
 				m.appState = stateBrowsing
 				m.viewport.SetContent("")
+				m.err = nil // Clear any previous errors
 				return m, nil
 			}
 		}
 	case stateLoading:
+		var cmd tea.Cmd
+		m.spinner, cmd = m.spinner.Update(msg)
+		return m, cmd
 		// In loading state, we only listen for tool output
 		if msg, ok := msg.(toolOutputMsg); ok {
 			m.viewport.SetContent(string(msg))
@@ -241,6 +252,10 @@
 			m.appState = stateOutput
 			return m, nil
 		}
+		if msg, ok := msg.(errMsg); ok {
+			m.appState = stateOutput
+			m.err = msg
+			m.viewport.SetContent(m.err.Error())
+			return m, nil
+		}
 	}
 
 	// Handle messages for the search input field
```

## 5. Update `View` method to display spinner and errors

Modify the `View` method to show the spinner when `stateLoading` is active and display errors if present.

```diff
--- a/main.go
+++ b/main.go
@@ -428,7 +428,10 @@
 		if m.appState == stateOutput {
 			return docStyle.Render(m.viewport.View())
 		}
-		return docStyle.Render(m.list.View())
+		if m.appState == stateLoading {
+			return fmt.Sprintf("%s Loading...", m.spinner.View())
+		}
+		return docStyle.Render(m.list.View() + "
" + m.spinner.View())
 	}
 }
```

## 6. Modify `captureOutput` to capture stderr and return errors

Update `captureOutput` to return an `errMsg` if the command fails, including stderr in the error message.

```diff
--- a/main.go
+++ b/main.go
@@ -459,10 +459,21 @@
 	return func() tea.Msg {
 		cmd := exec.Command(t.Bin, t.Args...)
 		var stdout, stderr bytes.Buffer
-		cmd.Stdout = &stdout
-		cmd.Stderr = &stderr
+		cmd.Stdout = &stdout // Capture standard output
+		cmd.Stderr = &stderr // Capture standard error
 
 		err := cmd.Run()
+		if err != nil {
+			// If there's an error, return an errMsg with combined output
+			return errMsg(fmt.Errorf("Error executing tool '%s': %v\n%s%s", t.Name, err, stdout.String(), stderr.String()))
+		}
+		if stderr.Len() > 0 {
+			// Even if cmd.Run() didn't return an error, if stderr has content,
+			// consider it an issue or at least something to show the user.
+			return errMsg(fmt.Errorf("Tool '%s' produced warnings/errors:\n%s%s", t.Name, stdout.String(), stderr.String()))
+		}
+
+		// If no errors and no stderr, return the standard output
 		return toolOutputMsg(stdout.Bytes())
 	}
 }
```

## 7. Define `errMsg` type

```diff
--- a/main.go
+++ b/main.go
@@ -100,6 +100,10 @@
 }
 
 type toolOutputMsg []byte
+
+// errMsg is used to pass errors between goroutines.
+type errMsg error
+
 type appState int
 
 const (
```

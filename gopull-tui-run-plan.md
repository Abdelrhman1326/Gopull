# Gopull TUI — Getting It Running (No Styling Yet)

Goal: a plain, functional TUI before lipgloss.

Checklist:

- [ ] `go build ./...` passes
- [ ] `go run .` opens the app
- [ ] ↑/↓ (or `j`/`k`) move the list cursor
- [ ] `enter` advances, `esc` goes back
- [ ] `ctrl+c` quits
- [ ] typing in the URL field works

---

## 1. Compile fixes

`internal/ui/enums.go` — lists only accept values implementing `list.Item`:

```go
func (e downloadEngine) FilterValue() string { return string(e) }
func (q downloadQuality) FilterValue() string { return string(q) }
```

`internal/ui/update.go` — two errors:

```go
// m.downloadMode.Value() doesn't exist
if e, ok := m.downloadMode.SelectedItem().(downloadEngine); ok {
	m.engine = e
}

// "enums" package doesn't exist
selected, ok := m.qualityList.SelectedItem().(downloadQuality)
```

---

## 2. `main.go`

Nothing runs and nothing consumes `Model.Msgs` yet.

```go
func main() {
	m := ui.New()
	p := tea.NewProgram(m)

	go func() {
		for msg := range m.Msgs {
			p.Send(msg)
		}
	}()

	if _, err := p.Run(); err != nil {
		log.Fatal(err)
	}
}
```

Without the goroutine, channel sends eventually block (64-slot buffer).

---

## 3. Fill the lists in `New` (`internal/ui/model.go`)

They're currently `list.New(nil, ...)` — empty.

```go
func New() Model {
	ti := textinput.New()
	ti.Placeholder = "https://youtube.com/watch?v=..."

	m := Model{
		screen:  ScreenMenu,
		engine:  video,
		quality: Quality1080p,
		dir:     "downloads",
		ctx:     context.Background(),

		urlInput: ti,
		downloadMode: list.New(
			[]list.Item{video, audio, playlist, audioPlaylist},
			list.NewDefaultDelegate(), 0, 0),
		qualityList: list.New(
			[]list.Item{Quality144p, Quality240p, Quality360p, Quality480p,
				Quality720p, Quality1080p, Quality1440p},
			list.NewDefaultDelegate(), 0, 0),

		Msgs: make(chan tea.Msg, 64),
	}

	m.downloadMode.Title = "Download type"
	m.qualityList.Title = "Quality"

	// The defaults bind esc/q to quit and enter/esc to filtering,
	// which conflicts with our own key handling.
	m.downloadMode.SetFilteringEnabled(false)
	m.downloadMode.DisableQuitKeybindings()
	m.qualityList.SetFilteringEnabled(false)
	m.qualityList.DisableQuitKeybindings()

	return m
}
```

Sizes are `0x0` here; `WindowSizeMsg` sets them in step 4.

---

## 4. `Update` plumbing (`internal/ui/update.go`)

### 4.1 Quit + window size

```go
case tea.KeyPressMsg:
	if msg.String() == "ctrl+c" {
		return m, tea.Quit
	}
	// screen handling below

case tea.WindowSizeMsg:
	m.width, m.height = msg.Width, msg.Height
	m.downloadMode.SetSize(msg.Width, msg.Height)
	m.qualityList.SetSize(msg.Width, msg.Height)
	m.urlInput.SetWidth(msg.Width)
```

Without the size, lists render nothing.

### 4.2 List screens (arrows need forwarding, enter does not)

```go
case ScreenDownloadMode:
	switch msg.String() {
	case "enter":
		if e, ok := m.downloadMode.SelectedItem().(downloadEngine); ok {
			m.engine = e
			m.screen = ScreenURLInput
			cmd := m.urlInput.Focus() // returns a blink command
			return m, cmd
		}
		return m, nil
	case "esc":
		return m, tea.Quit
	}

	var cmd tea.Cmd
	m.downloadMode, cmd = m.downloadMode.Update(msg)
	return m, cmd
```

`list.Update` handles ↑/↓/j/k; you handle `enter`/`esc`. Do **not** forward `esc` — the list's default binding quits the app.

`ScreenQualitySelection` is the same pattern with `m.qualityList` and `downloadQuality`, then:

```go
m.quality = q
m.screen = ScreenLoading
return m, m.fetchDownloadInfo()
```

### 4.3 URL input (typing needs forwarding)

```go
case ScreenURLInput:
	if msg.String() == "esc" {
		m.urlInput.Blur()
		m.screen = ScreenDownloadMode
		return m, nil
	}

	var cmd tea.Cmd
	m.urlInput, cmd = m.urlInput.Update(msg)

	if msg.String() == "enter" {
		m.url = m.urlInput.Value()

		if m.engine == audio || m.engine == audioPlaylist {
			m.screen = ScreenLoading
			return m, tea.Batch(cmd, m.fetchDownloadInfo())
		}
		m.screen = ScreenQualitySelection
	}

	return m, cmd
```

`Focus()` on entry is required; without it the input ignores keys.

### 4.4 Non-key messages

Cursor blink arrives as `cursor.BlinkMsg`. Forward non-key messages to the input at the end of `Update`:

```go
if m.screen == ScreenURLInput {
	var cmd tea.Cmd
	m.urlInput, cmd = m.urlInput.Update(msg)
	return m, cmd
}

return m, nil
```

### 4.5 Result messages

Add `status`, `name`, `totalSize`, `count` to `Model`.

```go
case downloadProgressMsg:
	m.status = msg.status
	m.progress = msg.progress // < 0 means indeterminate

case downloadFinishedMsg:
	if msg.err != nil {
		m.err = msg.err
		m.screen = ScreenError
		return m, nil
	}
	m.screen = ScreenCompleted

case infoFinishedMsg:
	if msg.err != nil {
		m.err = msg.err
		m.screen = ScreenError
		return m, nil
	}
	m.name, m.totalSize, m.count = msg.name, msg.totalSize, msg.count
	m.screen = ScreenConfirmation
```

---

## 5. Minimal `View`

Working lists are invisible until rendered.

```go
switch m.screen {
case ScreenMenu, ScreenLoading:
	content = "Gopull\n\nPreparing..."

case ScreenDownloadMode:
	content = m.downloadMode.View()

case ScreenURLInput:
	content = "Enter URL\n\n" + m.urlInput.View() + "\n\nenter: next   esc: back"

case ScreenQualitySelection:
	content = m.qualityList.View()

case ScreenConfirmation:
	content = fmt.Sprintf("%s\n\n%.2f MB, %d item(s)\n\ny: download   n/esc: back",
		m.name, m.totalSize/1024/1024, m.count)

case ScreenDownloading:
	if m.progress < 0 {
		content = m.status + "\n\nworking..."
	} else {
		content = fmt.Sprintf("%s\n\n%.0f%%", m.status, m.progress*100)
	}

case ScreenCompleted:
	content = "Done!\n\nenter: another   ctrl+c: quit"

case ScreenError:
	content = "Error\n\n" + m.err.Error() + "\n\nenter/esc: back"
}
```

Add `fmt` to the imports if needed.

---

## 6. Caveats

- `Init` runs `tools.Setup()` first, so the app sits on "Preparing..." until setup finishes.
- `yt-dlp -U` writes directly to `os.Stdout`, which can scramble the TUI during setup.
- List items render as raw enum values (`video`, `144`, ...). Fine until styling.

package internal

import "github.com/egoist/mygo/ui"

var _ Tab = (*loggerTab)(nil)

type loggerTab struct {
}

// Init implements [Tab].
func (l *loggerTab) Init() {}

// Key implements [Tab].
func (l *loggerTab) Key() string {
	return "logger"
}

// MenuItem implements [Tab].
func (l *loggerTab) MenuItem(c *ui.Context) ui.Element {
	return ui.Button(c, text("日志", "Logger"))
}

// View implements [Tab].
func (l *loggerTab) View(c *ui.Context) {
	ui.Text(c, text("日志", "Logger")).TextAlign(ui.Center).FontSize(18)
	str := memoryLogWriter.String()
	ui.TextArea(c, &str).FillHeight()
}

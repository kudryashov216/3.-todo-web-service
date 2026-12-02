package intlogger

type Logger interface {
	WriteLog(string) error
	ReadLog() (string, error)
	CloseLog()
}

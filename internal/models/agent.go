package models

type AgentInput struct {
	ChatID          int64
	MessageID       int64 // telegram message ID of the user's message
	Prompt          string
	FilePath        string // local path to downloaded attachment, if any
	ReplyToSender   string // who sent the message being replied to (empty if not a reply)
	ReplyToContent  string // content of the message being replied to (empty if not a reply)
	ReplyToFilePath string // local path to replied-to message's attachment, if any
	GroupContext    string // buffered group chat messages preceding the mention, if any
	Model          string // override model (e.g. "claude-haiku-4-5-20251001"); empty = CLI default
}

type AgentOutput struct {
	Result string
	Status string // "success" or "error"
	Error  string
}

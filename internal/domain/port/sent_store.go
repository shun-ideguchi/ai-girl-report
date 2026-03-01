package port

// SentStore は送信済み記事IDの永続化を担うポート。
type SentStore interface {
	LoadSentIDs() (map[string]bool, error)
	SaveSentIDs(ids []string) error
}

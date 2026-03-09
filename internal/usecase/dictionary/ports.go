package dictionary

type DictionaryPort interface {
	ActiveDictionaryID(userID int64) (string, error)
}

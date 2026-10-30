package schemes

type CreateApiKey struct {
	TwinID  int64  `json:"twin_id"`
	HashKey string `json:"-"`
}
type AnswerApiKey struct {
	Key string `json:"key"`
}

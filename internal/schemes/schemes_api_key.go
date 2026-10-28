package schemes

type CreateApiKey struct {
	CompanyID int64  `json:"company_id"`
	HashKey   string `json:"-"`
}

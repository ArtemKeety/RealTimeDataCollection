package schemes

type CreateCompany struct {
	Name string `json:"name"`
}

type IncludeInCompany struct {
	ProfileID int64 `json:"profile_id"`
	CompanyID int64 `json:"company_id"`
}

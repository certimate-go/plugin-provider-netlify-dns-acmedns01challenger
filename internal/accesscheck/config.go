package accesscheck

const accessProviderType = "netlify"

type accessConfig struct {
	ApiToken string `json:"apiToken"`
}

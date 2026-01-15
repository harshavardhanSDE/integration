package models

type OAuthTokenResponse struct {
	AccessToken   string `json:"access_token"`
	WorkspaceName string `json:"workspace_name"`
	BotId         string `json:"bot_id"`
}

type SearchResponse struct {
	Results []struct {
		ID string `json:"id"`
	} `json:"results"`
}

type RichTextObject struct {
	RichText []struct {
		PlainText string `json:"plain_text"`
	} `json:"rich_text"`
}

type Block struct {
	Type      string          `json:"type"`
	Paragraph *RichTextObject `json:"paragraph,omitempty"`
}
type BlockResponse struct {
	Results []Block `json:"results"`
}

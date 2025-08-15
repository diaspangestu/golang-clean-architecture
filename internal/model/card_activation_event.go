package model

type CardActivationEvent struct {
	Action         string `json:"action"`
	CardNo         string `json:"cardNo"`
	AccNo          string `json:"accNo"`
	IdNumber       string `json:"idNumber"`
	Name           string `json:"name"`
	CIF            string `json:"cif"`
	BranchCode     string `json:"branchCode"`
	CardType       string `json:"cardType"`
	UserMain       string `json:"userMaintain"`
	UserActivation string `json:"userActivation"`
}

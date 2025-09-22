package web

type WebResponse struct {
	Code   int    `json:"code"`
	Status string `json:"status"`
	Data   any    `json:"data"`
}

type NoDataWebResponse struct {
	Code   int    `json:"code"`
	Status string `json:"status"`
}

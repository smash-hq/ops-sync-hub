package dto

type Response struct {
	Code int              `json:"code"`
	Msg  string           `json:"msg"`
	Data *AttributionData `json:"data,omitempty"`
}

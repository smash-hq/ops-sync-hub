package dto

const (
	CodeSuccess     = 0
	CodeServerError = 5000

	// Client errors
	CodeJsonErr              = 10000
	CodeParamsErr            = 1000
	CodeMissingAppKey        = 1001
	CodeMissingTimestamp     = 1002
	CodeFingerprintFormatErr = 1003
	CodeMissingDevice        = 1004
	CodeMissingSDK           = 1005
	CodeTimestampInvalid     = 2003
	CodeNoAttributionFound   = 2001
	CodeAttributionExpired   = 2002
	CodeRateLimitExceeded    = 3000
	CodeAppKeyInvalid        = 40011
)

const (
	MsgSuccess     = "success"
	MSGServerError = "server error"
	MsgJsonErr     = "invalid json"

	// Parameter errors
	MsgParamsErr            = "invalid or missing parameters"
	MsgMissingAppKey        = "missing required parameter `app_key`"
	MsgAppKeyInvalid        = "`app_key` is invalid or not activated"
	MsgMissingDevice        = "missing required parameter `device`"
	MsgMissingTimestamp     = "missing required parameter `timestamp`"
	MsgMissingSDK           = "missing required parameter `sdk_source`"
	MsgFingerprintFormatErr = "fingerprint format error"
	MsgTimestampInvalid     = "timestamp expired"
	MsgRateLimitExceeded    = "rate limit exceeded"

	// Attribution errors
	MsgNoAttributionFound = "no attribution found"
	MsgAttributionExpired = "attribution expired (24h)"
)

var CodeMsgMap = map[int]string{
	CodeSuccess:     MsgSuccess,
	CodeServerError: MSGServerError,
	CodeJsonErr:     MsgJsonErr,

	// Client errors
	CodeParamsErr:            MsgParamsErr,
	CodeMissingSDK:           MsgMissingSDK,
	CodeMissingAppKey:        MsgMissingAppKey,
	CodeMissingDevice:        MsgMissingDevice,
	CodeMissingTimestamp:     MsgMissingTimestamp,
	CodeFingerprintFormatErr: MsgFingerprintFormatErr,
	CodeTimestampInvalid:     MsgTimestampInvalid,
	CodeRateLimitExceeded:    MsgRateLimitExceeded,
	CodeAttributionExpired:   MsgAttributionExpired,
	CodeNoAttributionFound:   MsgNoAttributionFound,
	CodeAppKeyInvalid:        MsgAppKeyInvalid,
}
var MsgCodeMap = map[string]int{
	MsgSuccess:              CodeSuccess,
	MSGServerError:          CodeServerError,
	MsgJsonErr:              CodeJsonErr,
	MsgParamsErr:            CodeParamsErr,
	MsgMissingSDK:           CodeMissingSDK,
	MsgMissingAppKey:        CodeMissingAppKey,
	MsgMissingDevice:        CodeMissingDevice,
	MsgMissingTimestamp:     CodeMissingTimestamp,
	MsgFingerprintFormatErr: CodeFingerprintFormatErr,
	MsgTimestampInvalid:     CodeTimestampInvalid,
	MsgRateLimitExceeded:    CodeRateLimitExceeded,
	MsgAttributionExpired:   CodeAttributionExpired,
	MsgNoAttributionFound:   CodeNoAttributionFound,
	MsgAppKeyInvalid:        CodeAppKeyInvalid,
}

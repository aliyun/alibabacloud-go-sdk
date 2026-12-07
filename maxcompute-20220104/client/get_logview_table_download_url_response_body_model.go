// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetLogviewTableDownloadUrlResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v string) *GetLogviewTableDownloadUrlResponseBody
	GetData() *string
	SetErrorCode(v string) *GetLogviewTableDownloadUrlResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *GetLogviewTableDownloadUrlResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *GetLogviewTableDownloadUrlResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *GetLogviewTableDownloadUrlResponseBody
	GetRequestId() *string
}

type GetLogviewTableDownloadUrlResponseBody struct {
	// The temporary signed URL used to download the LogView table data of the job instance.
	//
	// example:
	//
	// https://download.example.com/logview/table.csv
	Data *string `json:"data,omitempty" xml:"data,omitempty"`
	// The error code. This parameter is empty if the request is successful.
	//
	// example:
	//
	// NO_PERMISSION
	ErrorCode *string `json:"errorCode,omitempty" xml:"errorCode,omitempty"`
	// The error message. This parameter is empty if the request is successful.
	//
	// example:
	//
	// Access denied.
	ErrorMsg *string `json:"errorMsg,omitempty" xml:"errorMsg,omitempty"`
	// The HTTP status code in the response body. This parameter is empty if the query is successful.
	//
	// example:
	//
	// 200
	HttpCode *int32 `json:"httpCode,omitempty" xml:"httpCode,omitempty"`
	// The unique identifier of the request. You can use this ID for troubleshooting.
	//
	// example:
	//
	// 4C10A9B2-301D-4D8F-A772-7EC99C000001
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s GetLogviewTableDownloadUrlResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetLogviewTableDownloadUrlResponseBody) GoString() string {
	return s.String()
}

func (s *GetLogviewTableDownloadUrlResponseBody) GetData() *string {
	return s.Data
}

func (s *GetLogviewTableDownloadUrlResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *GetLogviewTableDownloadUrlResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *GetLogviewTableDownloadUrlResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *GetLogviewTableDownloadUrlResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetLogviewTableDownloadUrlResponseBody) SetData(v string) *GetLogviewTableDownloadUrlResponseBody {
	s.Data = &v
	return s
}

func (s *GetLogviewTableDownloadUrlResponseBody) SetErrorCode(v string) *GetLogviewTableDownloadUrlResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *GetLogviewTableDownloadUrlResponseBody) SetErrorMsg(v string) *GetLogviewTableDownloadUrlResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *GetLogviewTableDownloadUrlResponseBody) SetHttpCode(v int32) *GetLogviewTableDownloadUrlResponseBody {
	s.HttpCode = &v
	return s
}

func (s *GetLogviewTableDownloadUrlResponseBody) SetRequestId(v string) *GetLogviewTableDownloadUrlResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetLogviewTableDownloadUrlResponseBody) Validate() error {
	return dara.Validate(s)
}

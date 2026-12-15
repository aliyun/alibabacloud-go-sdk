// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDownloadProtectedOriginalResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *DownloadProtectedOriginalResponseBody
	GetCode() *string
	SetData(v *DownloadProtectedOriginalResponseBodyData) *DownloadProtectedOriginalResponseBody
	GetData() *DownloadProtectedOriginalResponseBodyData
	SetHttpStatusCode(v int32) *DownloadProtectedOriginalResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *DownloadProtectedOriginalResponseBody
	GetMessage() *string
	SetRequestId(v string) *DownloadProtectedOriginalResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *DownloadProtectedOriginalResponseBody
	GetSuccess() *bool
}

type DownloadProtectedOriginalResponseBody struct {
	// 请求成功时返回 SUCCESS，失败时返回对应的错误码。
	//
	// example:
	//
	// SUCCESS
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// 本次鉴权后解封的字节。原件响应不应被缓存。
	Data *DownloadProtectedOriginalResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// 本次请求返回的 HTTP 状态码。
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"httpStatusCode,omitempty" xml:"httpStatusCode,omitempty"`
	// 请求的处理结果。请求失败时，可结合 code 查看原因。
	//
	// example:
	//
	// success
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// 本次请求的唯一标识。排查问题时，请提供此 ID。
	//
	// example:
	//
	// A4B61D85-7B55-4CE2-A1AC-117D60F34026
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// 请求成功时返回 true，失败时返回 false。
	//
	// example:
	//
	// true
	Success *bool `json:"success,omitempty" xml:"success,omitempty"`
}

func (s DownloadProtectedOriginalResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DownloadProtectedOriginalResponseBody) GoString() string {
	return s.String()
}

func (s *DownloadProtectedOriginalResponseBody) GetCode() *string {
	return s.Code
}

func (s *DownloadProtectedOriginalResponseBody) GetData() *DownloadProtectedOriginalResponseBodyData {
	return s.Data
}

func (s *DownloadProtectedOriginalResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *DownloadProtectedOriginalResponseBody) GetMessage() *string {
	return s.Message
}

func (s *DownloadProtectedOriginalResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DownloadProtectedOriginalResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DownloadProtectedOriginalResponseBody) SetCode(v string) *DownloadProtectedOriginalResponseBody {
	s.Code = &v
	return s
}

func (s *DownloadProtectedOriginalResponseBody) SetData(v *DownloadProtectedOriginalResponseBodyData) *DownloadProtectedOriginalResponseBody {
	s.Data = v
	return s
}

func (s *DownloadProtectedOriginalResponseBody) SetHttpStatusCode(v int32) *DownloadProtectedOriginalResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *DownloadProtectedOriginalResponseBody) SetMessage(v string) *DownloadProtectedOriginalResponseBody {
	s.Message = &v
	return s
}

func (s *DownloadProtectedOriginalResponseBody) SetRequestId(v string) *DownloadProtectedOriginalResponseBody {
	s.RequestId = &v
	return s
}

func (s *DownloadProtectedOriginalResponseBody) SetSuccess(v bool) *DownloadProtectedOriginalResponseBody {
	s.Success = &v
	return s
}

func (s *DownloadProtectedOriginalResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DownloadProtectedOriginalResponseBodyData struct {
	// 本次读取的资产 ID。
	//
	// example:
	//
	// asset-001
	AssetId *string `json:"assetId,omitempty" xml:"assetId,omitempty"`
	// 原件原始字节的标准 Base64 编码。
	//
	// example:
	//
	// dGVzdA==
	ContentBase64 *string `json:"contentBase64,omitempty" xml:"contentBase64,omitempty"`
	// 供调用方保存时使用。
	//
	// example:
	//
	// guide.txt
	FileName *string `json:"fileName,omitempty" xml:"fileName,omitempty"`
}

func (s DownloadProtectedOriginalResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s DownloadProtectedOriginalResponseBodyData) GoString() string {
	return s.String()
}

func (s *DownloadProtectedOriginalResponseBodyData) GetAssetId() *string {
	return s.AssetId
}

func (s *DownloadProtectedOriginalResponseBodyData) GetContentBase64() *string {
	return s.ContentBase64
}

func (s *DownloadProtectedOriginalResponseBodyData) GetFileName() *string {
	return s.FileName
}

func (s *DownloadProtectedOriginalResponseBodyData) SetAssetId(v string) *DownloadProtectedOriginalResponseBodyData {
	s.AssetId = &v
	return s
}

func (s *DownloadProtectedOriginalResponseBodyData) SetContentBase64(v string) *DownloadProtectedOriginalResponseBodyData {
	s.ContentBase64 = &v
	return s
}

func (s *DownloadProtectedOriginalResponseBodyData) SetFileName(v string) *DownloadProtectedOriginalResponseBodyData {
	s.FileName = &v
	return s
}

func (s *DownloadProtectedOriginalResponseBodyData) Validate() error {
	return dara.Validate(s)
}

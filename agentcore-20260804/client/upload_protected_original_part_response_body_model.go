// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUploadProtectedOriginalPartResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *UploadProtectedOriginalPartResponseBody
	GetCode() *string
	SetData(v *UploadProtectedOriginalPartResponseBodyData) *UploadProtectedOriginalPartResponseBody
	GetData() *UploadProtectedOriginalPartResponseBodyData
	SetHttpStatusCode(v int32) *UploadProtectedOriginalPartResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *UploadProtectedOriginalPartResponseBody
	GetMessage() *string
	SetRequestId(v string) *UploadProtectedOriginalPartResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *UploadProtectedOriginalPartResponseBody
	GetSuccess() *bool
}

type UploadProtectedOriginalPartResponseBody struct {
	// 请求成功时返回 SUCCESS，失败时返回对应的错误码。
	//
	// example:
	//
	// SUCCESS
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// 只确认本片已保存。全部分片上传后再提交原件。
	Data *UploadProtectedOriginalPartResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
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
	// 返回 true 表示当前分片已保存。全部分片上传成功后，请调用 CompleteProtectedOriginalUpload 合并原件。
	//
	// example:
	//
	// true
	Success *bool `json:"success,omitempty" xml:"success,omitempty"`
}

func (s UploadProtectedOriginalPartResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UploadProtectedOriginalPartResponseBody) GoString() string {
	return s.String()
}

func (s *UploadProtectedOriginalPartResponseBody) GetCode() *string {
	return s.Code
}

func (s *UploadProtectedOriginalPartResponseBody) GetData() *UploadProtectedOriginalPartResponseBodyData {
	return s.Data
}

func (s *UploadProtectedOriginalPartResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *UploadProtectedOriginalPartResponseBody) GetMessage() *string {
	return s.Message
}

func (s *UploadProtectedOriginalPartResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UploadProtectedOriginalPartResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *UploadProtectedOriginalPartResponseBody) SetCode(v string) *UploadProtectedOriginalPartResponseBody {
	s.Code = &v
	return s
}

func (s *UploadProtectedOriginalPartResponseBody) SetData(v *UploadProtectedOriginalPartResponseBodyData) *UploadProtectedOriginalPartResponseBody {
	s.Data = v
	return s
}

func (s *UploadProtectedOriginalPartResponseBody) SetHttpStatusCode(v int32) *UploadProtectedOriginalPartResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *UploadProtectedOriginalPartResponseBody) SetMessage(v string) *UploadProtectedOriginalPartResponseBody {
	s.Message = &v
	return s
}

func (s *UploadProtectedOriginalPartResponseBody) SetRequestId(v string) *UploadProtectedOriginalPartResponseBody {
	s.RequestId = &v
	return s
}

func (s *UploadProtectedOriginalPartResponseBody) SetSuccess(v bool) *UploadProtectedOriginalPartResponseBody {
	s.Success = &v
	return s
}

func (s *UploadProtectedOriginalPartResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UploadProtectedOriginalPartResponseBodyData struct {
	// 完整文件原始字节的 SHA-256，64 位小写十六进制。
	//
	// example:
	//
	// 9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08
	FileSha256 *string `json:"fileSha256,omitempty" xml:"fileSha256,omitempty"`
	// 解码后的总字节数，范围为 1 至 52428800。
	//
	// example:
	//
	// 4
	FileSize *int64 `json:"fileSize,omitempty" xml:"fileSize,omitempty"`
	// 按 4 MiB 计算，末片可以更小。
	//
	// example:
	//
	// 1
	PartCount *int32 `json:"partCount,omitempty" xml:"partCount,omitempty"`
	// 从 1 开始，最多 13 片。
	//
	// example:
	//
	// 1
	PartNumber *int32 `json:"partNumber,omitempty" xml:"partNumber,omitempty"`
	// 本片原始字节的 SHA-256，64 位小写十六进制。
	//
	// example:
	//
	// 9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08
	PartSha256 *string `json:"partSha256,omitempty" xml:"partSha256,omitempty"`
}

func (s UploadProtectedOriginalPartResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s UploadProtectedOriginalPartResponseBodyData) GoString() string {
	return s.String()
}

func (s *UploadProtectedOriginalPartResponseBodyData) GetFileSha256() *string {
	return s.FileSha256
}

func (s *UploadProtectedOriginalPartResponseBodyData) GetFileSize() *int64 {
	return s.FileSize
}

func (s *UploadProtectedOriginalPartResponseBodyData) GetPartCount() *int32 {
	return s.PartCount
}

func (s *UploadProtectedOriginalPartResponseBodyData) GetPartNumber() *int32 {
	return s.PartNumber
}

func (s *UploadProtectedOriginalPartResponseBodyData) GetPartSha256() *string {
	return s.PartSha256
}

func (s *UploadProtectedOriginalPartResponseBodyData) SetFileSha256(v string) *UploadProtectedOriginalPartResponseBodyData {
	s.FileSha256 = &v
	return s
}

func (s *UploadProtectedOriginalPartResponseBodyData) SetFileSize(v int64) *UploadProtectedOriginalPartResponseBodyData {
	s.FileSize = &v
	return s
}

func (s *UploadProtectedOriginalPartResponseBodyData) SetPartCount(v int32) *UploadProtectedOriginalPartResponseBodyData {
	s.PartCount = &v
	return s
}

func (s *UploadProtectedOriginalPartResponseBodyData) SetPartNumber(v int32) *UploadProtectedOriginalPartResponseBodyData {
	s.PartNumber = &v
	return s
}

func (s *UploadProtectedOriginalPartResponseBodyData) SetPartSha256(v string) *UploadProtectedOriginalPartResponseBodyData {
	s.PartSha256 = &v
	return s
}

func (s *UploadProtectedOriginalPartResponseBodyData) Validate() error {
	return dara.Validate(s)
}

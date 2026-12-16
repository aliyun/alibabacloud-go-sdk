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
	// The business status code. Returns SUCCESS if the request succeeds, or the corresponding error code if the request fails.
	//
	// example:
	//
	// SUCCESS
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// Confirms only that the current part is saved. Submit the original file after all parts are uploaded.
	Data *UploadProtectedOriginalPartResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The HTTP status code returned for the request.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"httpStatusCode,omitempty" xml:"httpStatusCode,omitempty"`
	// The processing result of the request. If the request fails, you can check the cause based on the code.
	//
	// example:
	//
	// success
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// The unique identifier of the request. Provide this ID when you troubleshoot issues.
	//
	// example:
	//
	// A4B61D85-7B55-4CE2-A1AC-117D60F34026
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// Indicates whether the request is successful. A value of true indicates that the current part is saved. After all parts are uploaded, call CompleteProtectedOriginalUpload to merge the original file.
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
	// The SHA-256 hash of the raw bytes of the complete file, represented as a 64-character lowercase hexadecimal string.
	//
	// example:
	//
	// 9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08
	FileSha256 *string `json:"fileSha256,omitempty" xml:"fileSha256,omitempty"`
	// The total number of bytes after decoding. Valid values: 1 to 52428800.
	//
	// example:
	//
	// 4
	FileSize *int64 `json:"fileSize,omitempty" xml:"fileSize,omitempty"`
	// The total number of parts calculated based on a size of 4 MiB per part. The last part can be smaller.
	//
	// example:
	//
	// 1
	PartCount *int32 `json:"partCount,omitempty" xml:"partCount,omitempty"`
	// The sequence number of the part, starting from 1. A maximum of 13 parts are supported.
	//
	// example:
	//
	// 1
	PartNumber *int32 `json:"partNumber,omitempty" xml:"partNumber,omitempty"`
	// The SHA-256 hash of the raw bytes of the current part, represented as a 64-character lowercase hexadecimal string.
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

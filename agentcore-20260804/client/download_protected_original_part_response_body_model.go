// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDownloadProtectedOriginalPartResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *DownloadProtectedOriginalPartResponseBody
	GetCode() *string
	SetData(v *DownloadProtectedOriginalPartResponseBodyData) *DownloadProtectedOriginalPartResponseBody
	GetData() *DownloadProtectedOriginalPartResponseBodyData
	SetHttpStatusCode(v int32) *DownloadProtectedOriginalPartResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *DownloadProtectedOriginalPartResponseBody
	GetMessage() *string
	SetRequestId(v string) *DownloadProtectedOriginalPartResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *DownloadProtectedOriginalPartResponseBody
	GetSuccess() *bool
}

type DownloadProtectedOriginalPartResponseBody struct {
	// Returns SUCCESS if the request succeeds, or the corresponding error code if the request fails.
	//
	// example:
	//
	// SUCCESS
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The bytes unsealed after the current authentication. Do not cache responses for original files.
	Data *DownloadProtectedOriginalPartResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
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
	// Indicates whether the request is successful.
	//
	// example:
	//
	// true
	Success *bool `json:"success,omitempty" xml:"success,omitempty"`
}

func (s DownloadProtectedOriginalPartResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DownloadProtectedOriginalPartResponseBody) GoString() string {
	return s.String()
}

func (s *DownloadProtectedOriginalPartResponseBody) GetCode() *string {
	return s.Code
}

func (s *DownloadProtectedOriginalPartResponseBody) GetData() *DownloadProtectedOriginalPartResponseBodyData {
	return s.Data
}

func (s *DownloadProtectedOriginalPartResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *DownloadProtectedOriginalPartResponseBody) GetMessage() *string {
	return s.Message
}

func (s *DownloadProtectedOriginalPartResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DownloadProtectedOriginalPartResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DownloadProtectedOriginalPartResponseBody) SetCode(v string) *DownloadProtectedOriginalPartResponseBody {
	s.Code = &v
	return s
}

func (s *DownloadProtectedOriginalPartResponseBody) SetData(v *DownloadProtectedOriginalPartResponseBodyData) *DownloadProtectedOriginalPartResponseBody {
	s.Data = v
	return s
}

func (s *DownloadProtectedOriginalPartResponseBody) SetHttpStatusCode(v int32) *DownloadProtectedOriginalPartResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *DownloadProtectedOriginalPartResponseBody) SetMessage(v string) *DownloadProtectedOriginalPartResponseBody {
	s.Message = &v
	return s
}

func (s *DownloadProtectedOriginalPartResponseBody) SetRequestId(v string) *DownloadProtectedOriginalPartResponseBody {
	s.RequestId = &v
	return s
}

func (s *DownloadProtectedOriginalPartResponseBody) SetSuccess(v bool) *DownloadProtectedOriginalPartResponseBody {
	s.Success = &v
	return s
}

func (s *DownloadProtectedOriginalPartResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DownloadProtectedOriginalPartResponseBodyData struct {
	// The ID of the asset read in this request.
	//
	// example:
	//
	// asset-001
	AssetId *string `json:"assetId,omitempty" xml:"assetId,omitempty"`
	// The standard Base64 encoding of the original bytes of the current part.
	//
	// example:
	//
	// dGVzdA==
	ContentBase64 *string `json:"contentBase64,omitempty" xml:"contentBase64,omitempty"`
	// The file name used by the caller when saving the file.
	//
	// example:
	//
	// guide.txt
	FileName *string `json:"fileName,omitempty" xml:"fileName,omitempty"`
	// The SHA-256 hash of the original bytes of the complete file, represented as a 64-character lowercase hexadecimal string.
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
	// The total number of parts calculated based on 4 MiB per part. The last part can be smaller.
	//
	// example:
	//
	// 1
	PartCount *int32 `json:"partCount,omitempty" xml:"partCount,omitempty"`
	// The sequence number of the part. Valid values: 1 to 13.
	//
	// example:
	//
	// 1
	PartNumber *int32 `json:"partNumber,omitempty" xml:"partNumber,omitempty"`
	// The SHA-256 hash of the original bytes of the current part, represented as a 64-character lowercase hexadecimal string.
	//
	// example:
	//
	// 9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08
	PartSha256 *string `json:"partSha256,omitempty" xml:"partSha256,omitempty"`
}

func (s DownloadProtectedOriginalPartResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s DownloadProtectedOriginalPartResponseBodyData) GoString() string {
	return s.String()
}

func (s *DownloadProtectedOriginalPartResponseBodyData) GetAssetId() *string {
	return s.AssetId
}

func (s *DownloadProtectedOriginalPartResponseBodyData) GetContentBase64() *string {
	return s.ContentBase64
}

func (s *DownloadProtectedOriginalPartResponseBodyData) GetFileName() *string {
	return s.FileName
}

func (s *DownloadProtectedOriginalPartResponseBodyData) GetFileSha256() *string {
	return s.FileSha256
}

func (s *DownloadProtectedOriginalPartResponseBodyData) GetFileSize() *int64 {
	return s.FileSize
}

func (s *DownloadProtectedOriginalPartResponseBodyData) GetPartCount() *int32 {
	return s.PartCount
}

func (s *DownloadProtectedOriginalPartResponseBodyData) GetPartNumber() *int32 {
	return s.PartNumber
}

func (s *DownloadProtectedOriginalPartResponseBodyData) GetPartSha256() *string {
	return s.PartSha256
}

func (s *DownloadProtectedOriginalPartResponseBodyData) SetAssetId(v string) *DownloadProtectedOriginalPartResponseBodyData {
	s.AssetId = &v
	return s
}

func (s *DownloadProtectedOriginalPartResponseBodyData) SetContentBase64(v string) *DownloadProtectedOriginalPartResponseBodyData {
	s.ContentBase64 = &v
	return s
}

func (s *DownloadProtectedOriginalPartResponseBodyData) SetFileName(v string) *DownloadProtectedOriginalPartResponseBodyData {
	s.FileName = &v
	return s
}

func (s *DownloadProtectedOriginalPartResponseBodyData) SetFileSha256(v string) *DownloadProtectedOriginalPartResponseBodyData {
	s.FileSha256 = &v
	return s
}

func (s *DownloadProtectedOriginalPartResponseBodyData) SetFileSize(v int64) *DownloadProtectedOriginalPartResponseBodyData {
	s.FileSize = &v
	return s
}

func (s *DownloadProtectedOriginalPartResponseBodyData) SetPartCount(v int32) *DownloadProtectedOriginalPartResponseBodyData {
	s.PartCount = &v
	return s
}

func (s *DownloadProtectedOriginalPartResponseBodyData) SetPartNumber(v int32) *DownloadProtectedOriginalPartResponseBodyData {
	s.PartNumber = &v
	return s
}

func (s *DownloadProtectedOriginalPartResponseBodyData) SetPartSha256(v string) *DownloadProtectedOriginalPartResponseBodyData {
	s.PartSha256 = &v
	return s
}

func (s *DownloadProtectedOriginalPartResponseBodyData) Validate() error {
	return dara.Validate(s)
}

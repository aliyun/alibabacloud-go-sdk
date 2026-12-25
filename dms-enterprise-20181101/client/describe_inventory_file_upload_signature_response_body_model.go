// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeInventoryFileUploadSignatureResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *DescribeInventoryFileUploadSignatureResponseBodyData) *DescribeInventoryFileUploadSignatureResponseBody
	GetData() *DescribeInventoryFileUploadSignatureResponseBodyData
	SetErrorCode(v string) *DescribeInventoryFileUploadSignatureResponseBody
	GetErrorCode() *string
	SetErrorMessage(v string) *DescribeInventoryFileUploadSignatureResponseBody
	GetErrorMessage() *string
	SetRequestId(v string) *DescribeInventoryFileUploadSignatureResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *DescribeInventoryFileUploadSignatureResponseBody
	GetSuccess() *bool
}

type DescribeInventoryFileUploadSignatureResponseBody struct {
	// The OSS direct upload signature information.
	Data *DescribeInventoryFileUploadSignatureResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The error code.
	//
	// example:
	//
	// UnknownError
	ErrorCode *string `json:"ErrorCode,omitempty" xml:"ErrorCode,omitempty"`
	// The error message.
	//
	// example:
	//
	// UnknownError
	ErrorMessage *string `json:"ErrorMessage,omitempty" xml:"ErrorMessage,omitempty"`
	// Id of the request
	//
	// example:
	//
	// 0C1CB646-1DE4-4AD0-B4A4-7D47DD52E931
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request was successful.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s DescribeInventoryFileUploadSignatureResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeInventoryFileUploadSignatureResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeInventoryFileUploadSignatureResponseBody) GetData() *DescribeInventoryFileUploadSignatureResponseBodyData {
	return s.Data
}

func (s *DescribeInventoryFileUploadSignatureResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *DescribeInventoryFileUploadSignatureResponseBody) GetErrorMessage() *string {
	return s.ErrorMessage
}

func (s *DescribeInventoryFileUploadSignatureResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeInventoryFileUploadSignatureResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DescribeInventoryFileUploadSignatureResponseBody) SetData(v *DescribeInventoryFileUploadSignatureResponseBodyData) *DescribeInventoryFileUploadSignatureResponseBody {
	s.Data = v
	return s
}

func (s *DescribeInventoryFileUploadSignatureResponseBody) SetErrorCode(v string) *DescribeInventoryFileUploadSignatureResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *DescribeInventoryFileUploadSignatureResponseBody) SetErrorMessage(v string) *DescribeInventoryFileUploadSignatureResponseBody {
	s.ErrorMessage = &v
	return s
}

func (s *DescribeInventoryFileUploadSignatureResponseBody) SetRequestId(v string) *DescribeInventoryFileUploadSignatureResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeInventoryFileUploadSignatureResponseBody) SetSuccess(v bool) *DescribeInventoryFileUploadSignatureResponseBody {
	s.Success = &v
	return s
}

func (s *DescribeInventoryFileUploadSignatureResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribeInventoryFileUploadSignatureResponseBodyData struct {
	// The maximum file size allowed for uploads.
	//
	// example:
	//
	// 209715200
	MaxFileSizeBytes *int64 `json:"MaxFileSizeBytes,omitempty" xml:"MaxFileSizeBytes,omitempty"`
	// The parameter set that specifies the derived key.
	//
	// example:
	//
	// eyJleHBpcmFxxx
	OssCredential *string `json:"OssCredential,omitempty" xml:"OssCredential,omitempty"`
	// The time of the request in ISO 8601 format.
	//
	// example:
	//
	// 20260617T093434Z
	OssDate *string `json:"OssDate,omitempty" xml:"OssDate,omitempty"`
	// The STS token used to upload files to OSS. The token is valid for 1 hour.
	//
	// example:
	//
	// CAIS5QJ1q6Ft5xxx
	OssSecurityToken *string `json:"OssSecurityToken,omitempty" xml:"OssSecurityToken,omitempty"`
	// The description information used for signature authentication.
	//
	// example:
	//
	// 6475cdb70e1a5xxx
	OssSignature *string `json:"OssSignature,omitempty" xml:"OssSignature,omitempty"`
	// The signature version and algorithm.
	//
	// example:
	//
	// OSS4-HMAC-SHA256
	OssSignatureVersion *string `json:"OssSignatureVersion,omitempty" xml:"OssSignatureVersion,omitempty"`
	// The policy content.
	//
	// example:
	//
	// eyJleHBpcxxx
	Policy *string `json:"Policy,omitempty" xml:"Policy,omitempty"`
	// The path for file uploads.
	//
	// example:
	//
	// metaagent_inventory/xxx
	UploadDir *string `json:"UploadDir,omitempty" xml:"UploadDir,omitempty"`
	// The destination address for file uploads.
	//
	// example:
	//
	// https://dms-metaagentxxx
	UploadHost *string `json:"UploadHost,omitempty" xml:"UploadHost,omitempty"`
}

func (s DescribeInventoryFileUploadSignatureResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s DescribeInventoryFileUploadSignatureResponseBodyData) GoString() string {
	return s.String()
}

func (s *DescribeInventoryFileUploadSignatureResponseBodyData) GetMaxFileSizeBytes() *int64 {
	return s.MaxFileSizeBytes
}

func (s *DescribeInventoryFileUploadSignatureResponseBodyData) GetOssCredential() *string {
	return s.OssCredential
}

func (s *DescribeInventoryFileUploadSignatureResponseBodyData) GetOssDate() *string {
	return s.OssDate
}

func (s *DescribeInventoryFileUploadSignatureResponseBodyData) GetOssSecurityToken() *string {
	return s.OssSecurityToken
}

func (s *DescribeInventoryFileUploadSignatureResponseBodyData) GetOssSignature() *string {
	return s.OssSignature
}

func (s *DescribeInventoryFileUploadSignatureResponseBodyData) GetOssSignatureVersion() *string {
	return s.OssSignatureVersion
}

func (s *DescribeInventoryFileUploadSignatureResponseBodyData) GetPolicy() *string {
	return s.Policy
}

func (s *DescribeInventoryFileUploadSignatureResponseBodyData) GetUploadDir() *string {
	return s.UploadDir
}

func (s *DescribeInventoryFileUploadSignatureResponseBodyData) GetUploadHost() *string {
	return s.UploadHost
}

func (s *DescribeInventoryFileUploadSignatureResponseBodyData) SetMaxFileSizeBytes(v int64) *DescribeInventoryFileUploadSignatureResponseBodyData {
	s.MaxFileSizeBytes = &v
	return s
}

func (s *DescribeInventoryFileUploadSignatureResponseBodyData) SetOssCredential(v string) *DescribeInventoryFileUploadSignatureResponseBodyData {
	s.OssCredential = &v
	return s
}

func (s *DescribeInventoryFileUploadSignatureResponseBodyData) SetOssDate(v string) *DescribeInventoryFileUploadSignatureResponseBodyData {
	s.OssDate = &v
	return s
}

func (s *DescribeInventoryFileUploadSignatureResponseBodyData) SetOssSecurityToken(v string) *DescribeInventoryFileUploadSignatureResponseBodyData {
	s.OssSecurityToken = &v
	return s
}

func (s *DescribeInventoryFileUploadSignatureResponseBodyData) SetOssSignature(v string) *DescribeInventoryFileUploadSignatureResponseBodyData {
	s.OssSignature = &v
	return s
}

func (s *DescribeInventoryFileUploadSignatureResponseBodyData) SetOssSignatureVersion(v string) *DescribeInventoryFileUploadSignatureResponseBodyData {
	s.OssSignatureVersion = &v
	return s
}

func (s *DescribeInventoryFileUploadSignatureResponseBodyData) SetPolicy(v string) *DescribeInventoryFileUploadSignatureResponseBodyData {
	s.Policy = &v
	return s
}

func (s *DescribeInventoryFileUploadSignatureResponseBodyData) SetUploadDir(v string) *DescribeInventoryFileUploadSignatureResponseBodyData {
	s.UploadDir = &v
	return s
}

func (s *DescribeInventoryFileUploadSignatureResponseBodyData) SetUploadHost(v string) *DescribeInventoryFileUploadSignatureResponseBodyData {
	s.UploadHost = &v
	return s
}

func (s *DescribeInventoryFileUploadSignatureResponseBodyData) Validate() error {
	return dara.Validate(s)
}

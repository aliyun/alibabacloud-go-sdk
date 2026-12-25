// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateUserCloudAccessResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *CreateUserCloudAccessResponseBody
	GetCode() *string
	SetData(v *CreateUserCloudAccessResponseBodyData) *CreateUserCloudAccessResponseBody
	GetData() *CreateUserCloudAccessResponseBodyData
	SetMessage(v string) *CreateUserCloudAccessResponseBody
	GetMessage() *string
	SetRequestId(v string) *CreateUserCloudAccessResponseBody
	GetRequestId() *string
	SetSuccess(v string) *CreateUserCloudAccessResponseBody
	GetSuccess() *string
}

type CreateUserCloudAccessResponseBody struct {
	// example:
	//
	// 200
	Code *string                                `json:"Code,omitempty" xml:"Code,omitempty"`
	Data *CreateUserCloudAccessResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// example:
	//
	// success
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// example:
	//
	// f12ab3e8-76a9-4f2b-8c10-2d31ae479006
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// example:
	//
	// true
	Success *string `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s CreateUserCloudAccessResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateUserCloudAccessResponseBody) GoString() string {
	return s.String()
}

func (s *CreateUserCloudAccessResponseBody) GetCode() *string {
	return s.Code
}

func (s *CreateUserCloudAccessResponseBody) GetData() *CreateUserCloudAccessResponseBodyData {
	return s.Data
}

func (s *CreateUserCloudAccessResponseBody) GetMessage() *string {
	return s.Message
}

func (s *CreateUserCloudAccessResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateUserCloudAccessResponseBody) GetSuccess() *string {
	return s.Success
}

func (s *CreateUserCloudAccessResponseBody) SetCode(v string) *CreateUserCloudAccessResponseBody {
	s.Code = &v
	return s
}

func (s *CreateUserCloudAccessResponseBody) SetData(v *CreateUserCloudAccessResponseBodyData) *CreateUserCloudAccessResponseBody {
	s.Data = v
	return s
}

func (s *CreateUserCloudAccessResponseBody) SetMessage(v string) *CreateUserCloudAccessResponseBody {
	s.Message = &v
	return s
}

func (s *CreateUserCloudAccessResponseBody) SetRequestId(v string) *CreateUserCloudAccessResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateUserCloudAccessResponseBody) SetSuccess(v string) *CreateUserCloudAccessResponseBody {
	s.Success = &v
	return s
}

func (s *CreateUserCloudAccessResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateUserCloudAccessResponseBodyData struct {
	// example:
	//
	// AWS 业务监控接入
	CloudAccessDesc *string `json:"CloudAccessDesc,omitempty" xml:"CloudAccessDesc,omitempty"`
	// example:
	//
	// uoo5ql3lmh1hnbditdlpsl3026
	CloudAccessId *string `json:"CloudAccessId,omitempty" xml:"CloudAccessId,omitempty"`
	// example:
	//
	// AKI***LE
	CloudAccessKeyIdDigest *string `json:"CloudAccessKeyIdDigest,omitempty" xml:"CloudAccessKeyIdDigest,omitempty"`
	// example:
	//
	// wJa***EY
	CloudAccessSecretDigest *string `json:"CloudAccessSecretDigest,omitempty" xml:"CloudAccessSecretDigest,omitempty"`
	// example:
	//
	// aws
	CloudType *string `json:"CloudType,omitempty" xml:"CloudType,omitempty"`
	// example:
	//
	// 123456
	CloudUserId *string `json:"CloudUserId,omitempty" xml:"CloudUserId,omitempty"`
	// example:
	//
	// cn-hangzhou
	KmsKeyRegion *string `json:"KmsKeyRegion,omitempty" xml:"KmsKeyRegion,omitempty"`
	// example:
	//
	// d20***fe930
	KmsMainKeyId *string `json:"KmsMainKeyId,omitempty" xml:"KmsMainKeyId,omitempty"`
}

func (s CreateUserCloudAccessResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s CreateUserCloudAccessResponseBodyData) GoString() string {
	return s.String()
}

func (s *CreateUserCloudAccessResponseBodyData) GetCloudAccessDesc() *string {
	return s.CloudAccessDesc
}

func (s *CreateUserCloudAccessResponseBodyData) GetCloudAccessId() *string {
	return s.CloudAccessId
}

func (s *CreateUserCloudAccessResponseBodyData) GetCloudAccessKeyIdDigest() *string {
	return s.CloudAccessKeyIdDigest
}

func (s *CreateUserCloudAccessResponseBodyData) GetCloudAccessSecretDigest() *string {
	return s.CloudAccessSecretDigest
}

func (s *CreateUserCloudAccessResponseBodyData) GetCloudType() *string {
	return s.CloudType
}

func (s *CreateUserCloudAccessResponseBodyData) GetCloudUserId() *string {
	return s.CloudUserId
}

func (s *CreateUserCloudAccessResponseBodyData) GetKmsKeyRegion() *string {
	return s.KmsKeyRegion
}

func (s *CreateUserCloudAccessResponseBodyData) GetKmsMainKeyId() *string {
	return s.KmsMainKeyId
}

func (s *CreateUserCloudAccessResponseBodyData) SetCloudAccessDesc(v string) *CreateUserCloudAccessResponseBodyData {
	s.CloudAccessDesc = &v
	return s
}

func (s *CreateUserCloudAccessResponseBodyData) SetCloudAccessId(v string) *CreateUserCloudAccessResponseBodyData {
	s.CloudAccessId = &v
	return s
}

func (s *CreateUserCloudAccessResponseBodyData) SetCloudAccessKeyIdDigest(v string) *CreateUserCloudAccessResponseBodyData {
	s.CloudAccessKeyIdDigest = &v
	return s
}

func (s *CreateUserCloudAccessResponseBodyData) SetCloudAccessSecretDigest(v string) *CreateUserCloudAccessResponseBodyData {
	s.CloudAccessSecretDigest = &v
	return s
}

func (s *CreateUserCloudAccessResponseBodyData) SetCloudType(v string) *CreateUserCloudAccessResponseBodyData {
	s.CloudType = &v
	return s
}

func (s *CreateUserCloudAccessResponseBodyData) SetCloudUserId(v string) *CreateUserCloudAccessResponseBodyData {
	s.CloudUserId = &v
	return s
}

func (s *CreateUserCloudAccessResponseBodyData) SetKmsKeyRegion(v string) *CreateUserCloudAccessResponseBodyData {
	s.KmsKeyRegion = &v
	return s
}

func (s *CreateUserCloudAccessResponseBodyData) SetKmsMainKeyId(v string) *CreateUserCloudAccessResponseBodyData {
	s.KmsMainKeyId = &v
	return s
}

func (s *CreateUserCloudAccessResponseBodyData) Validate() error {
	return dara.Validate(s)
}

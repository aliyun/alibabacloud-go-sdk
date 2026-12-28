// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateUserCloudAccessRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCloudAccessDesc(v string) *CreateUserCloudAccessRequest
	GetCloudAccessDesc() *string
	SetCloudAccessKey(v string) *CreateUserCloudAccessRequest
	GetCloudAccessKey() *string
	SetCloudAccessSecret(v string) *CreateUserCloudAccessRequest
	GetCloudAccessSecret() *string
	SetCloudType(v string) *CreateUserCloudAccessRequest
	GetCloudType() *string
	SetCloudUserId(v string) *CreateUserCloudAccessRequest
	GetCloudUserId() *string
	SetKmsKeyRegion(v string) *CreateUserCloudAccessRequest
	GetKmsKeyRegion() *string
	SetKmsMainKeyId(v string) *CreateUserCloudAccessRequest
	GetKmsMainKeyId() *string
}

type CreateUserCloudAccessRequest struct {
	// The description of the third-party cloud access record. The description must not contain an AccessKey ID or AccessKey Secret.
	//
	// example:
	//
	// AWS business monitoring access
	CloudAccessDesc *string `json:"CloudAccessDesc,omitempty" xml:"CloudAccessDesc,omitempty"`
	// The AccessKey ID issued by the third-party cloud, paired with CloudAccessSecret.
	//
	// This parameter is required.
	//
	// example:
	//
	// AKIAIOSFODNN****MPLE
	CloudAccessKey *string `json:"CloudAccessKey,omitempty" xml:"CloudAccessKey,omitempty"`
	// The AccessKey Secret of the third-party cloud, paired with CloudAccessKey.
	//
	// This parameter is required.
	//
	// example:
	//
	// wJalrXUtnFEMI/K7MD****bPxRfiCYEXAMPLEKEY
	CloudAccessSecret *string `json:"CloudAccessSecret,omitempty" xml:"CloudAccessSecret,omitempty"`
	// The identifier of the third-party cloud vendor. `aws` indicates Amazon Web Services.
	//
	// This parameter is required.
	//
	// example:
	//
	// aws
	CloudType *string `json:"CloudType,omitempty" xml:"CloudType,omitempty"`
	// The identifier of the third-party cloud user, used to distinguish different access identities.
	//
	// This parameter is required.
	//
	// example:
	//
	// 123456
	CloudUserId *string `json:"CloudUserId,omitempty" xml:"CloudUserId,omitempty"`
	// The region ID of the Alibaba Cloud KMS master key. The CloudMonitor monitoring service invokes KMS in this region to generate a data key (DK).
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	KmsKeyRegion *string `json:"KmsKeyRegion,omitempty" xml:"KmsKeyRegion,omitempty"`
	// The key ID of the Alibaba Cloud KMS master key used to protect the data key (DK). The data key (DK) is used to encrypt the third-party cloud access keys.
	//
	// example:
	//
	// d2083c5a-4b76-4a9e-****-8a21f26fe930
	KmsMainKeyId *string `json:"KmsMainKeyId,omitempty" xml:"KmsMainKeyId,omitempty"`
}

func (s CreateUserCloudAccessRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateUserCloudAccessRequest) GoString() string {
	return s.String()
}

func (s *CreateUserCloudAccessRequest) GetCloudAccessDesc() *string {
	return s.CloudAccessDesc
}

func (s *CreateUserCloudAccessRequest) GetCloudAccessKey() *string {
	return s.CloudAccessKey
}

func (s *CreateUserCloudAccessRequest) GetCloudAccessSecret() *string {
	return s.CloudAccessSecret
}

func (s *CreateUserCloudAccessRequest) GetCloudType() *string {
	return s.CloudType
}

func (s *CreateUserCloudAccessRequest) GetCloudUserId() *string {
	return s.CloudUserId
}

func (s *CreateUserCloudAccessRequest) GetKmsKeyRegion() *string {
	return s.KmsKeyRegion
}

func (s *CreateUserCloudAccessRequest) GetKmsMainKeyId() *string {
	return s.KmsMainKeyId
}

func (s *CreateUserCloudAccessRequest) SetCloudAccessDesc(v string) *CreateUserCloudAccessRequest {
	s.CloudAccessDesc = &v
	return s
}

func (s *CreateUserCloudAccessRequest) SetCloudAccessKey(v string) *CreateUserCloudAccessRequest {
	s.CloudAccessKey = &v
	return s
}

func (s *CreateUserCloudAccessRequest) SetCloudAccessSecret(v string) *CreateUserCloudAccessRequest {
	s.CloudAccessSecret = &v
	return s
}

func (s *CreateUserCloudAccessRequest) SetCloudType(v string) *CreateUserCloudAccessRequest {
	s.CloudType = &v
	return s
}

func (s *CreateUserCloudAccessRequest) SetCloudUserId(v string) *CreateUserCloudAccessRequest {
	s.CloudUserId = &v
	return s
}

func (s *CreateUserCloudAccessRequest) SetKmsKeyRegion(v string) *CreateUserCloudAccessRequest {
	s.KmsKeyRegion = &v
	return s
}

func (s *CreateUserCloudAccessRequest) SetKmsMainKeyId(v string) *CreateUserCloudAccessRequest {
	s.KmsMainKeyId = &v
	return s
}

func (s *CreateUserCloudAccessRequest) Validate() error {
	return dara.Validate(s)
}

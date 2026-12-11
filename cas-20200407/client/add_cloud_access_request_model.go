// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAddCloudAccessRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCloudName(v string) *AddCloudAccessRequest
	GetCloudName() *string
	SetSecretId(v string) *AddCloudAccessRequest
	GetSecretId() *string
	SetSecretKey(v string) *AddCloudAccessRequest
	GetSecretKey() *string
}

type AddCloudAccessRequest struct {
	// The cloud service provider. Currently, only Tencent Cloud (**Tencent**) is supported. Note: This parameter is actually required. If it is not provided, the API returns a MissingParameter (400) error.
	//
	// example:
	//
	// Tencent
	CloudName *string `json:"CloudName,omitempty" xml:"CloudName,omitempty"`
	// The secret ID for accessing cloud resource sets. Note: This parameter is actually required. If it is not provided, the API returns a MissingParameter (400) error.
	//
	// example:
	//
	// SecretId
	SecretId *string `json:"SecretId,omitempty" xml:"SecretId,omitempty"`
	// The secret of the access key. Valid values:
	//
	// 1. If AkType is set to primary:
	//
	// - **Tencent**: the SecretAccessKey of the primary account
	//
	// 2. If AkType is set to sub:
	//
	// - **Tencent**: the SecretAccessKey of the sub-account
	//
	// Note: This parameter is actually required. If it is not provided, the API returns a MissingParameter (400) error.
	//
	// example:
	//
	// SecretKey
	SecretKey *string `json:"SecretKey,omitempty" xml:"SecretKey,omitempty"`
}

func (s AddCloudAccessRequest) String() string {
	return dara.Prettify(s)
}

func (s AddCloudAccessRequest) GoString() string {
	return s.String()
}

func (s *AddCloudAccessRequest) GetCloudName() *string {
	return s.CloudName
}

func (s *AddCloudAccessRequest) GetSecretId() *string {
	return s.SecretId
}

func (s *AddCloudAccessRequest) GetSecretKey() *string {
	return s.SecretKey
}

func (s *AddCloudAccessRequest) SetCloudName(v string) *AddCloudAccessRequest {
	s.CloudName = &v
	return s
}

func (s *AddCloudAccessRequest) SetSecretId(v string) *AddCloudAccessRequest {
	s.SecretId = &v
	return s
}

func (s *AddCloudAccessRequest) SetSecretKey(v string) *AddCloudAccessRequest {
	s.SecretKey = &v
	return s
}

func (s *AddCloudAccessRequest) Validate() error {
	return dara.Validate(s)
}

// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListPrivateRegistryListRequest interface {
	dara.Model
	String() string
	GoString() string
	SetRegistryType(v string) *ListPrivateRegistryListRequest
	GetRegistryType() *string
	SetResourceDirectoryAccountId(v int64) *ListPrivateRegistryListRequest
	GetResourceDirectoryAccountId() *int64
}

type ListPrivateRegistryListRequest struct {
	// The type of the image repository. Valid values:
	//
	// - **acr**: ACR
	//
	// - **harbor**: Harbor
	//
	// - **quay**: Quay
	//
	// - **CI/CD**: Jenkins
	//
	// example:
	//
	// harbor
	RegistryType               *string `json:"RegistryType,omitempty" xml:"RegistryType,omitempty"`
	ResourceDirectoryAccountId *int64  `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s ListPrivateRegistryListRequest) String() string {
	return dara.Prettify(s)
}

func (s ListPrivateRegistryListRequest) GoString() string {
	return s.String()
}

func (s *ListPrivateRegistryListRequest) GetRegistryType() *string {
	return s.RegistryType
}

func (s *ListPrivateRegistryListRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *ListPrivateRegistryListRequest) SetRegistryType(v string) *ListPrivateRegistryListRequest {
	s.RegistryType = &v
	return s
}

func (s *ListPrivateRegistryListRequest) SetResourceDirectoryAccountId(v int64) *ListPrivateRegistryListRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *ListPrivateRegistryListRequest) Validate() error {
	return dara.Validate(s)
}

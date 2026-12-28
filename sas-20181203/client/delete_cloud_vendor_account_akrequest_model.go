// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteCloudVendorAccountAKRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAuthId(v int64) *DeleteCloudVendorAccountAKRequest
	GetAuthId() *int64
	SetAuthModules(v []*string) *DeleteCloudVendorAccountAKRequest
	GetAuthModules() []*string
	SetResourceDirectoryAccountId(v int64) *DeleteCloudVendorAccountAKRequest
	GetResourceDirectoryAccountId() *int64
}

type DeleteCloudVendorAccountAKRequest struct {
	// The unique ID of the AK.
	//
	// > You can call the [DescribeCloudVendorAccountAKList](~~DescribeCloudVendorAccountAKList~~) operation to obtain the AuthId.
	//
	// > -
	//
	// This parameter is required.
	//
	// example:
	//
	// 2363
	AuthId *int64 `json:"AuthId,omitempty" xml:"AuthId,omitempty"`
	// The list of modules associated with the AK.
	AuthModules []*string `json:"AuthModules,omitempty" xml:"AuthModules,omitempty" type:"Repeated"`
	// The ID of the member accounts in the resource folder (Alibaba Cloud account). You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s DeleteCloudVendorAccountAKRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteCloudVendorAccountAKRequest) GoString() string {
	return s.String()
}

func (s *DeleteCloudVendorAccountAKRequest) GetAuthId() *int64 {
	return s.AuthId
}

func (s *DeleteCloudVendorAccountAKRequest) GetAuthModules() []*string {
	return s.AuthModules
}

func (s *DeleteCloudVendorAccountAKRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DeleteCloudVendorAccountAKRequest) SetAuthId(v int64) *DeleteCloudVendorAccountAKRequest {
	s.AuthId = &v
	return s
}

func (s *DeleteCloudVendorAccountAKRequest) SetAuthModules(v []*string) *DeleteCloudVendorAccountAKRequest {
	s.AuthModules = v
	return s
}

func (s *DeleteCloudVendorAccountAKRequest) SetResourceDirectoryAccountId(v int64) *DeleteCloudVendorAccountAKRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DeleteCloudVendorAccountAKRequest) Validate() error {
	return dara.Validate(s)
}

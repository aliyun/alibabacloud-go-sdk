// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetLocalDefaultRegionRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *GetLocalDefaultRegionRequest
	GetResourceDirectoryAccountId() *int64
	SetVendor(v string) *GetLocalDefaultRegionRequest
	GetVendor() *string
}

type GetLocalDefaultRegionRequest struct {
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain the value of this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The cloud asset vendor. Valid values:
	//
	// - **Tencent**: Tencent Cloud.
	//
	// - **HUAWEICLOUD**: HUAWEI CLOUD.
	//
	// - **Azure**: Azure.
	//
	// - **AWS**: AWS.
	//
	// This parameter is required. If you do not specify this parameter, the API returns an HTTP 400 error (code: -101).
	//
	// example:
	//
	// Tencent
	Vendor *string `json:"Vendor,omitempty" xml:"Vendor,omitempty"`
}

func (s GetLocalDefaultRegionRequest) String() string {
	return dara.Prettify(s)
}

func (s GetLocalDefaultRegionRequest) GoString() string {
	return s.String()
}

func (s *GetLocalDefaultRegionRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *GetLocalDefaultRegionRequest) GetVendor() *string {
	return s.Vendor
}

func (s *GetLocalDefaultRegionRequest) SetResourceDirectoryAccountId(v int64) *GetLocalDefaultRegionRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *GetLocalDefaultRegionRequest) SetVendor(v string) *GetLocalDefaultRegionRequest {
	s.Vendor = &v
	return s
}

func (s *GetLocalDefaultRegionRequest) Validate() error {
	return dara.Validate(s)
}

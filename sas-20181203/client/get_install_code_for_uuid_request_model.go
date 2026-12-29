// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetInstallCodeForUuidRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *GetInstallCodeForUuidRequest
	GetResourceDirectoryAccountId() *int64
	SetUuid(v string) *GetInstallCodeForUuidRequest
	GetUuid() *string
}

type GetInstallCodeForUuidRequest struct {
	// The ID of the member account in the resource directory (Alibaba Cloud account).
	//
	// > Invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The UUID of the server for which you want to query the client installation code.
	//
	//
	// > Invoke the [DescribeCloudCenterInstances](~~DescribeCloudCenterInstances~~) operation to obtain this parameter.
	//
	// Note: This operation only supports third-party cloud provider assets (assets whose Vendor is not ALIYUN, OUT, or IDC, such as Tencent Cloud, Huawei Cloud, AWS, Azure, and Volcengine). If you pass the UUID of an Alibaba Cloud ECS, on-premises IDC, or OUT asset, the system returns IllegalParameter (HTTP 400, error code -101). You do not need to invoke AddInstallCode to create an installation code in advance. If the asset does not have a valid installation code, the system automatically creates one.
	//
	// This parameter is required.
	//
	// example:
	//
	// eae0b46e-2155-422e-9565-ecc52c69****
	Uuid *string `json:"Uuid,omitempty" xml:"Uuid,omitempty"`
}

func (s GetInstallCodeForUuidRequest) String() string {
	return dara.Prettify(s)
}

func (s GetInstallCodeForUuidRequest) GoString() string {
	return s.String()
}

func (s *GetInstallCodeForUuidRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *GetInstallCodeForUuidRequest) GetUuid() *string {
	return s.Uuid
}

func (s *GetInstallCodeForUuidRequest) SetResourceDirectoryAccountId(v int64) *GetInstallCodeForUuidRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *GetInstallCodeForUuidRequest) SetUuid(v string) *GetInstallCodeForUuidRequest {
	s.Uuid = &v
	return s
}

func (s *GetInstallCodeForUuidRequest) Validate() error {
	return dara.Validate(s)
}

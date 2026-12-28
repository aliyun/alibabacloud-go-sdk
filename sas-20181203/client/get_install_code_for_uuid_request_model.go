// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetInstallCodeForUuidRequest interface {
	dara.Model
	String() string
	GoString() string
	SetUuid(v string) *GetInstallCodeForUuidRequest
	GetUuid() *string
}

type GetInstallCodeForUuidRequest struct {
	// The UUID of the server for which you want to query the client installation code.
	//
	//
	// > Invoke the [DescribeCloudCenterInstances](~~DescribeCloudCenterInstances~~) operation to obtain this parameter.
	//
	// Note: This operation supports only third-party cloud vendor assets, such as assets from Tencent Cloud, Huawei Cloud, AWS, Azure, and Volcengine. The Vendor parameter of these assets cannot be ALIYUN, OUT, or IDC. If you pass the UUID of an Alibaba Cloud ECS instance, an on-premises IDC asset, or an OUT asset, the system returns IllegalParameter (HTTP 400, error code -101). You do not need to invoke the AddInstallCode operation to create an installation code in advance. If the asset does not have a valid installation code, the system automatically creates one.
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

func (s *GetInstallCodeForUuidRequest) GetUuid() *string {
	return s.Uuid
}

func (s *GetInstallCodeForUuidRequest) SetUuid(v string) *GetInstallCodeForUuidRequest {
	s.Uuid = &v
	return s
}

func (s *GetInstallCodeForUuidRequest) Validate() error {
	return dara.Validate(s)
}

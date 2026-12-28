// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetServerlessAppAuthDetailRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppId(v string) *GetServerlessAppAuthDetailRequest
	GetAppId() *string
	SetAppRegionId(v string) *GetServerlessAppAuthDetailRequest
	GetAppRegionId() *string
	SetMachineType(v string) *GetServerlessAppAuthDetailRequest
	GetMachineType() *string
	SetResourceDirectoryAccountId(v int64) *GetServerlessAppAuthDetailRequest
	GetResourceDirectoryAccountId() *int64
	SetVendorType(v string) *GetServerlessAppAuthDetailRequest
	GetVendorType() *string
}

type GetServerlessAppAuthDetailRequest struct {
	// The ID of the Serverless App Engine (SAE) application. You can call the [ListMachineApps](~~ListMachineApps~~) operation to obtain the application ID. This parameter is required. If you do not specify this parameter, the API returns an HTTP 400 error with the error code missingParams.
	//
	// example:
	//
	// 3de9f2ac-f***769226df
	AppId *string `json:"AppId,omitempty" xml:"AppId,omitempty"`
	// The region ID of the application. This parameter is required. If you do not specify this parameter, the API returns an HTTP 400 error with the error code missingParams.
	//
	// example:
	//
	// cn-hangzhou
	AppRegionId *string `json:"AppRegionId,omitempty" xml:"AppRegionId,omitempty"`
	// The server type. Valid values:
	//
	// - **RunD**
	//
	// - **ECI**
	//
	// example:
	//
	// RunD
	MachineType *string `json:"MachineType,omitempty" xml:"MachineType,omitempty"`
	// The ID of the member accounts in the resource folder, which is an Alibaba Cloud account.
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The cloud service to which the application belongs. Valid values:
	//
	// - **ASK**
	//
	// - **SAE**
	//
	// - **ACS**
	//
	// example:
	//
	// SAE
	VendorType *string `json:"VendorType,omitempty" xml:"VendorType,omitempty"`
}

func (s GetServerlessAppAuthDetailRequest) String() string {
	return dara.Prettify(s)
}

func (s GetServerlessAppAuthDetailRequest) GoString() string {
	return s.String()
}

func (s *GetServerlessAppAuthDetailRequest) GetAppId() *string {
	return s.AppId
}

func (s *GetServerlessAppAuthDetailRequest) GetAppRegionId() *string {
	return s.AppRegionId
}

func (s *GetServerlessAppAuthDetailRequest) GetMachineType() *string {
	return s.MachineType
}

func (s *GetServerlessAppAuthDetailRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *GetServerlessAppAuthDetailRequest) GetVendorType() *string {
	return s.VendorType
}

func (s *GetServerlessAppAuthDetailRequest) SetAppId(v string) *GetServerlessAppAuthDetailRequest {
	s.AppId = &v
	return s
}

func (s *GetServerlessAppAuthDetailRequest) SetAppRegionId(v string) *GetServerlessAppAuthDetailRequest {
	s.AppRegionId = &v
	return s
}

func (s *GetServerlessAppAuthDetailRequest) SetMachineType(v string) *GetServerlessAppAuthDetailRequest {
	s.MachineType = &v
	return s
}

func (s *GetServerlessAppAuthDetailRequest) SetResourceDirectoryAccountId(v int64) *GetServerlessAppAuthDetailRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *GetServerlessAppAuthDetailRequest) SetVendorType(v string) *GetServerlessAppAuthDetailRequest {
	s.VendorType = &v
	return s
}

func (s *GetServerlessAppAuthDetailRequest) Validate() error {
	return dara.Validate(s)
}

// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeSasAttachRecordsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetApplicationId(v string) *DescribeSasAttachRecordsRequest
	GetApplicationId() *string
	SetAttachRegionId(v string) *DescribeSasAttachRecordsRequest
	GetAttachRegionId() *string
	SetAttachState(v int64) *DescribeSasAttachRecordsRequest
	GetAttachState() *int64
	SetAttachSwitch(v string) *DescribeSasAttachRecordsRequest
	GetAttachSwitch() *string
	SetEcsUuID(v string) *DescribeSasAttachRecordsRequest
	GetEcsUuID() *string
	SetHostIdList(v []*string) *DescribeSasAttachRecordsRequest
	GetHostIdList() []*string
	SetInstallState(v string) *DescribeSasAttachRecordsRequest
	GetInstallState() *string
	SetInstanceName(v string) *DescribeSasAttachRecordsRequest
	GetInstanceName() *string
	SetInternetIp(v string) *DescribeSasAttachRecordsRequest
	GetInternetIp() *string
	SetIntranetIp(v string) *DescribeSasAttachRecordsRequest
	GetIntranetIp() *string
	SetLang(v string) *DescribeSasAttachRecordsRequest
	GetLang() *string
	SetPageNumber(v int64) *DescribeSasAttachRecordsRequest
	GetPageNumber() *int64
	SetPageSize(v int64) *DescribeSasAttachRecordsRequest
	GetPageSize() *int64
	SetSaeAppId(v string) *DescribeSasAttachRecordsRequest
	GetSaeAppId() *string
	SetVendorName(v string) *DescribeSasAttachRecordsRequest
	GetVendorName() *string
}

type DescribeSasAttachRecordsRequest struct {
	// The application ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 67e280fb866f097cf07d****
	ApplicationId *string `json:"ApplicationId,omitempty" xml:"ApplicationId,omitempty"`
	// The region ID of the accessed asset.
	//
	// example:
	//
	// cn-hangzhou
	AttachRegionId *string `json:"AttachRegionId,omitempty" xml:"AttachRegionId,omitempty"`
	// The accessed state of the RASP probe. Valid values:
	//
	// - 0: All accessed.
	//
	// - 1: Partially accessed.
	//
	// - 2: Access failed.
	//
	// - 3: Accessing.
	//
	// - 4: Not accessed.
	//
	// example:
	//
	// 0
	AttachState *int64 `json:"AttachState,omitempty" xml:"AttachState,omitempty"`
	// The RASP probe access switch. Valid values:
	//
	// - ON: Enabled.
	//
	// - OFF: Disabled.
	//
	// example:
	//
	// ON
	AttachSwitch *string `json:"AttachSwitch,omitempty" xml:"AttachSwitch,omitempty"`
	// The UUID of the ECS asset in Security Center. If both EcsUuID and HostIdList are specified, only records that meet both conditions are returned.
	//
	// example:
	//
	// 00000000-0000-4000-8000-000000000001
	EcsUuID *string `json:"EcsUuID,omitempty" xml:"EcsUuID,omitempty"`
	// The host ID list. If both EcsUuID and HostIdList are specified, only records that meet both conditions are returned.
	HostIdList []*string `json:"HostIdList,omitempty" xml:"HostIdList,omitempty" type:"Repeated"`
	// The RASP probe installation status. The value is a numeric string and has the same meaning as the response parameter InstallState. Valid values:
	//
	// - 0: Installation succeeded.
	//
	// - 1: Installing.
	//
	// - 2: Installation failed.
	//
	// - 3: Installation timed out.
	//
	// - 4: Uninstallation succeeded.
	//
	// - 5: Uninstalling.
	//
	// - 6: Uninstallation failed.
	//
	// - 7: Uninstallation timed out.
	//
	// The list and count of host access records are filtered by this parameter. The list of SAE access records is not filtered by this parameter. If SaeAppId is specified, the SAE count is filtered by this parameter. If SaeAppId is not specified, neither the merged SAE list nor the count is filtered by this parameter.
	//
	// example:
	//
	// 0
	InstallState *string `json:"InstallState,omitempty" xml:"InstallState,omitempty"`
	// The instance name.
	//
	// example:
	//
	// Name
	InstanceName *string `json:"InstanceName,omitempty" xml:"InstanceName,omitempty"`
	// The public IP address.
	//
	// example:
	//
	// 152.6.52.1
	InternetIp *string `json:"InternetIp,omitempty" xml:"InternetIp,omitempty"`
	// The private IP address.
	//
	// example:
	//
	// 127.0.0.1
	IntranetIp *string `json:"IntranetIp,omitempty" xml:"IntranetIp,omitempty"`
	// The compatibility parameter. This parameter does not affect the response.
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The page number. Pages start from 1.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	PageNumber *int64 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries to return on each page. Valid values: 1 to 100.
	//
	// This parameter is required.
	//
	// example:
	//
	// 20
	PageSize *int64 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The application ID of Serverless App Engine (SAE) under the current account. The application is not required to belong to the application group specified by ApplicationId.
	//
	// example:
	//
	// 7171a6ca-d1cd-4928-8642-7d5cfe69****
	SaeAppId *string `json:"SaeAppId,omitempty" xml:"SaeAppId,omitempty"`
	// The name of the vendor to which the asset belongs.
	//
	// example:
	//
	// ALIYUN
	VendorName *string `json:"VendorName,omitempty" xml:"VendorName,omitempty"`
}

func (s DescribeSasAttachRecordsRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeSasAttachRecordsRequest) GoString() string {
	return s.String()
}

func (s *DescribeSasAttachRecordsRequest) GetApplicationId() *string {
	return s.ApplicationId
}

func (s *DescribeSasAttachRecordsRequest) GetAttachRegionId() *string {
	return s.AttachRegionId
}

func (s *DescribeSasAttachRecordsRequest) GetAttachState() *int64 {
	return s.AttachState
}

func (s *DescribeSasAttachRecordsRequest) GetAttachSwitch() *string {
	return s.AttachSwitch
}

func (s *DescribeSasAttachRecordsRequest) GetEcsUuID() *string {
	return s.EcsUuID
}

func (s *DescribeSasAttachRecordsRequest) GetHostIdList() []*string {
	return s.HostIdList
}

func (s *DescribeSasAttachRecordsRequest) GetInstallState() *string {
	return s.InstallState
}

func (s *DescribeSasAttachRecordsRequest) GetInstanceName() *string {
	return s.InstanceName
}

func (s *DescribeSasAttachRecordsRequest) GetInternetIp() *string {
	return s.InternetIp
}

func (s *DescribeSasAttachRecordsRequest) GetIntranetIp() *string {
	return s.IntranetIp
}

func (s *DescribeSasAttachRecordsRequest) GetLang() *string {
	return s.Lang
}

func (s *DescribeSasAttachRecordsRequest) GetPageNumber() *int64 {
	return s.PageNumber
}

func (s *DescribeSasAttachRecordsRequest) GetPageSize() *int64 {
	return s.PageSize
}

func (s *DescribeSasAttachRecordsRequest) GetSaeAppId() *string {
	return s.SaeAppId
}

func (s *DescribeSasAttachRecordsRequest) GetVendorName() *string {
	return s.VendorName
}

func (s *DescribeSasAttachRecordsRequest) SetApplicationId(v string) *DescribeSasAttachRecordsRequest {
	s.ApplicationId = &v
	return s
}

func (s *DescribeSasAttachRecordsRequest) SetAttachRegionId(v string) *DescribeSasAttachRecordsRequest {
	s.AttachRegionId = &v
	return s
}

func (s *DescribeSasAttachRecordsRequest) SetAttachState(v int64) *DescribeSasAttachRecordsRequest {
	s.AttachState = &v
	return s
}

func (s *DescribeSasAttachRecordsRequest) SetAttachSwitch(v string) *DescribeSasAttachRecordsRequest {
	s.AttachSwitch = &v
	return s
}

func (s *DescribeSasAttachRecordsRequest) SetEcsUuID(v string) *DescribeSasAttachRecordsRequest {
	s.EcsUuID = &v
	return s
}

func (s *DescribeSasAttachRecordsRequest) SetHostIdList(v []*string) *DescribeSasAttachRecordsRequest {
	s.HostIdList = v
	return s
}

func (s *DescribeSasAttachRecordsRequest) SetInstallState(v string) *DescribeSasAttachRecordsRequest {
	s.InstallState = &v
	return s
}

func (s *DescribeSasAttachRecordsRequest) SetInstanceName(v string) *DescribeSasAttachRecordsRequest {
	s.InstanceName = &v
	return s
}

func (s *DescribeSasAttachRecordsRequest) SetInternetIp(v string) *DescribeSasAttachRecordsRequest {
	s.InternetIp = &v
	return s
}

func (s *DescribeSasAttachRecordsRequest) SetIntranetIp(v string) *DescribeSasAttachRecordsRequest {
	s.IntranetIp = &v
	return s
}

func (s *DescribeSasAttachRecordsRequest) SetLang(v string) *DescribeSasAttachRecordsRequest {
	s.Lang = &v
	return s
}

func (s *DescribeSasAttachRecordsRequest) SetPageNumber(v int64) *DescribeSasAttachRecordsRequest {
	s.PageNumber = &v
	return s
}

func (s *DescribeSasAttachRecordsRequest) SetPageSize(v int64) *DescribeSasAttachRecordsRequest {
	s.PageSize = &v
	return s
}

func (s *DescribeSasAttachRecordsRequest) SetSaeAppId(v string) *DescribeSasAttachRecordsRequest {
	s.SaeAppId = &v
	return s
}

func (s *DescribeSasAttachRecordsRequest) SetVendorName(v string) *DescribeSasAttachRecordsRequest {
	s.VendorName = &v
	return s
}

func (s *DescribeSasAttachRecordsRequest) Validate() error {
	return dara.Validate(s)
}

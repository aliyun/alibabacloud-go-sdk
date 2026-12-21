// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeSasAttachRecordsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAccessList(v []*DescribeSasAttachRecordsResponseBodyAccessList) *DescribeSasAttachRecordsResponseBody
	GetAccessList() []*DescribeSasAttachRecordsResponseBodyAccessList
	SetRequestId(v string) *DescribeSasAttachRecordsResponseBody
	GetRequestId() *string
	SetTotalCount(v int64) *DescribeSasAttachRecordsResponseBody
	GetTotalCount() *int64
}

type DescribeSasAttachRecordsResponseBody struct {
	// The list of RASP probe access records, which can include host or SAE application access records.
	AccessList []*DescribeSasAttachRecordsResponseBodyAccessList `json:"AccessList,omitempty" xml:"AccessList,omitempty" type:"Repeated"`
	// The request ID.
	//
	// example:
	//
	// DF0B5683-6BD3-5FDC-AC67-774F8414DF0A
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The total number of access records. When SAE records are involved, the filtering and merging rules for the list and count are not completely consistent. This value is not guaranteed to be equal to the total number of records counted according to the list rules.
	//
	// example:
	//
	// 50
	TotalCount *int64 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s DescribeSasAttachRecordsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeSasAttachRecordsResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeSasAttachRecordsResponseBody) GetAccessList() []*DescribeSasAttachRecordsResponseBodyAccessList {
	return s.AccessList
}

func (s *DescribeSasAttachRecordsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeSasAttachRecordsResponseBody) GetTotalCount() *int64 {
	return s.TotalCount
}

func (s *DescribeSasAttachRecordsResponseBody) SetAccessList(v []*DescribeSasAttachRecordsResponseBodyAccessList) *DescribeSasAttachRecordsResponseBody {
	s.AccessList = v
	return s
}

func (s *DescribeSasAttachRecordsResponseBody) SetRequestId(v string) *DescribeSasAttachRecordsResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeSasAttachRecordsResponseBody) SetTotalCount(v int64) *DescribeSasAttachRecordsResponseBody {
	s.TotalCount = &v
	return s
}

func (s *DescribeSasAttachRecordsResponseBody) Validate() error {
	if s.AccessList != nil {
		for _, item := range s.AccessList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeSasAttachRecordsResponseBodyAccessList struct {
	// The total number of accessed assets.
	//
	// example:
	//
	// 1001
	AllAttachNum *int64 `json:"AllAttachNum,omitempty" xml:"AllAttachNum,omitempty"`
	// The type of the accessed asset. Valid values:
	//
	// - host: Host.
	//
	// - sae: SAE application.
	//
	// example:
	//
	// host
	AssetType *string `json:"AssetType,omitempty" xml:"AssetType,omitempty"`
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
	// The RASP probe installation message.
	//
	// example:
	//
	// null
	InstallMsg *string `json:"InstallMsg,omitempty" xml:"InstallMsg,omitempty"`
	// The RASP probe installation status. Valid values:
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
	// example:
	//
	// 0
	InstallState *int64 `json:"InstallState,omitempty" xml:"InstallState,omitempty"`
	// The instance name.
	//
	// example:
	//
	// ecs-arm
	InstanceName *string `json:"InstanceName,omitempty" xml:"InstanceName,omitempty"`
	// The public IP address.
	//
	// example:
	//
	// 158.162.6.9
	InternetIp *string `json:"InternetIp,omitempty" xml:"InternetIp,omitempty"`
	// The private IP address.
	//
	// example:
	//
	// 120.0.0.1
	IntranetIp *string `json:"IntranetIp,omitempty" xml:"IntranetIp,omitempty"`
	// The number of successfully accessed assets.
	//
	// example:
	//
	// 998
	SuccessAttachNum *int64 `json:"SuccessAttachNum,omitempty" xml:"SuccessAttachNum,omitempty"`
	// The target ID.
	//
	// example:
	//
	// 1001
	TargetId *string `json:"TargetId,omitempty" xml:"TargetId,omitempty"`
	// The name of the vendor to which the asset belongs.
	//
	// example:
	//
	// ALIYUN
	VendorName *string `json:"VendorName,omitempty" xml:"VendorName,omitempty"`
}

func (s DescribeSasAttachRecordsResponseBodyAccessList) String() string {
	return dara.Prettify(s)
}

func (s DescribeSasAttachRecordsResponseBodyAccessList) GoString() string {
	return s.String()
}

func (s *DescribeSasAttachRecordsResponseBodyAccessList) GetAllAttachNum() *int64 {
	return s.AllAttachNum
}

func (s *DescribeSasAttachRecordsResponseBodyAccessList) GetAssetType() *string {
	return s.AssetType
}

func (s *DescribeSasAttachRecordsResponseBodyAccessList) GetAttachRegionId() *string {
	return s.AttachRegionId
}

func (s *DescribeSasAttachRecordsResponseBodyAccessList) GetAttachState() *int64 {
	return s.AttachState
}

func (s *DescribeSasAttachRecordsResponseBodyAccessList) GetAttachSwitch() *string {
	return s.AttachSwitch
}

func (s *DescribeSasAttachRecordsResponseBodyAccessList) GetInstallMsg() *string {
	return s.InstallMsg
}

func (s *DescribeSasAttachRecordsResponseBodyAccessList) GetInstallState() *int64 {
	return s.InstallState
}

func (s *DescribeSasAttachRecordsResponseBodyAccessList) GetInstanceName() *string {
	return s.InstanceName
}

func (s *DescribeSasAttachRecordsResponseBodyAccessList) GetInternetIp() *string {
	return s.InternetIp
}

func (s *DescribeSasAttachRecordsResponseBodyAccessList) GetIntranetIp() *string {
	return s.IntranetIp
}

func (s *DescribeSasAttachRecordsResponseBodyAccessList) GetSuccessAttachNum() *int64 {
	return s.SuccessAttachNum
}

func (s *DescribeSasAttachRecordsResponseBodyAccessList) GetTargetId() *string {
	return s.TargetId
}

func (s *DescribeSasAttachRecordsResponseBodyAccessList) GetVendorName() *string {
	return s.VendorName
}

func (s *DescribeSasAttachRecordsResponseBodyAccessList) SetAllAttachNum(v int64) *DescribeSasAttachRecordsResponseBodyAccessList {
	s.AllAttachNum = &v
	return s
}

func (s *DescribeSasAttachRecordsResponseBodyAccessList) SetAssetType(v string) *DescribeSasAttachRecordsResponseBodyAccessList {
	s.AssetType = &v
	return s
}

func (s *DescribeSasAttachRecordsResponseBodyAccessList) SetAttachRegionId(v string) *DescribeSasAttachRecordsResponseBodyAccessList {
	s.AttachRegionId = &v
	return s
}

func (s *DescribeSasAttachRecordsResponseBodyAccessList) SetAttachState(v int64) *DescribeSasAttachRecordsResponseBodyAccessList {
	s.AttachState = &v
	return s
}

func (s *DescribeSasAttachRecordsResponseBodyAccessList) SetAttachSwitch(v string) *DescribeSasAttachRecordsResponseBodyAccessList {
	s.AttachSwitch = &v
	return s
}

func (s *DescribeSasAttachRecordsResponseBodyAccessList) SetInstallMsg(v string) *DescribeSasAttachRecordsResponseBodyAccessList {
	s.InstallMsg = &v
	return s
}

func (s *DescribeSasAttachRecordsResponseBodyAccessList) SetInstallState(v int64) *DescribeSasAttachRecordsResponseBodyAccessList {
	s.InstallState = &v
	return s
}

func (s *DescribeSasAttachRecordsResponseBodyAccessList) SetInstanceName(v string) *DescribeSasAttachRecordsResponseBodyAccessList {
	s.InstanceName = &v
	return s
}

func (s *DescribeSasAttachRecordsResponseBodyAccessList) SetInternetIp(v string) *DescribeSasAttachRecordsResponseBodyAccessList {
	s.InternetIp = &v
	return s
}

func (s *DescribeSasAttachRecordsResponseBodyAccessList) SetIntranetIp(v string) *DescribeSasAttachRecordsResponseBodyAccessList {
	s.IntranetIp = &v
	return s
}

func (s *DescribeSasAttachRecordsResponseBodyAccessList) SetSuccessAttachNum(v int64) *DescribeSasAttachRecordsResponseBodyAccessList {
	s.SuccessAttachNum = &v
	return s
}

func (s *DescribeSasAttachRecordsResponseBodyAccessList) SetTargetId(v string) *DescribeSasAttachRecordsResponseBodyAccessList {
	s.TargetId = &v
	return s
}

func (s *DescribeSasAttachRecordsResponseBodyAccessList) SetVendorName(v string) *DescribeSasAttachRecordsResponseBodyAccessList {
	s.VendorName = &v
	return s
}

func (s *DescribeSasAttachRecordsResponseBodyAccessList) Validate() error {
	return dara.Validate(s)
}

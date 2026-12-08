// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListGlobalDesktopRuleRelResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *ListGlobalDesktopRuleRelResponseBody
	GetCode() *string
	SetDesktops(v []*ListGlobalDesktopRuleRelResponseBodyDesktops) *ListGlobalDesktopRuleRelResponseBody
	GetDesktops() []*ListGlobalDesktopRuleRelResponseBodyDesktops
	SetHttpStatusCode(v int32) *ListGlobalDesktopRuleRelResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *ListGlobalDesktopRuleRelResponseBody
	GetMessage() *string
	SetPageNumber(v int32) *ListGlobalDesktopRuleRelResponseBody
	GetPageNumber() *int32
	SetPageSize(v int32) *ListGlobalDesktopRuleRelResponseBody
	GetPageSize() *int32
	SetRequestId(v string) *ListGlobalDesktopRuleRelResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *ListGlobalDesktopRuleRelResponseBody
	GetSuccess() *bool
	SetTotalCount(v int64) *ListGlobalDesktopRuleRelResponseBody
	GetTotalCount() *int64
}

type ListGlobalDesktopRuleRelResponseBody struct {
	// The result code.
	//
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The details of the cloud desktops.
	Desktops []*ListGlobalDesktopRuleRelResponseBodyDesktops `json:"Desktops,omitempty" xml:"Desktops,omitempty" type:"Repeated"`
	// The HTTP status code.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"HttpStatusCode,omitempty" xml:"HttpStatusCode,omitempty"`
	// The error message.
	//
	// example:
	//
	// success
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The page number of the current page in a paging query.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The maximum number of entries to return per page in a paging query.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 75F1CD18-42EE-5A1C-AB00-1068EC1*****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the operation is successful.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
	// The total number of entries returned.
	//
	// example:
	//
	// 0
	TotalCount *int64 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s ListGlobalDesktopRuleRelResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListGlobalDesktopRuleRelResponseBody) GoString() string {
	return s.String()
}

func (s *ListGlobalDesktopRuleRelResponseBody) GetCode() *string {
	return s.Code
}

func (s *ListGlobalDesktopRuleRelResponseBody) GetDesktops() []*ListGlobalDesktopRuleRelResponseBodyDesktops {
	return s.Desktops
}

func (s *ListGlobalDesktopRuleRelResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *ListGlobalDesktopRuleRelResponseBody) GetMessage() *string {
	return s.Message
}

func (s *ListGlobalDesktopRuleRelResponseBody) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListGlobalDesktopRuleRelResponseBody) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListGlobalDesktopRuleRelResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListGlobalDesktopRuleRelResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *ListGlobalDesktopRuleRelResponseBody) GetTotalCount() *int64 {
	return s.TotalCount
}

func (s *ListGlobalDesktopRuleRelResponseBody) SetCode(v string) *ListGlobalDesktopRuleRelResponseBody {
	s.Code = &v
	return s
}

func (s *ListGlobalDesktopRuleRelResponseBody) SetDesktops(v []*ListGlobalDesktopRuleRelResponseBodyDesktops) *ListGlobalDesktopRuleRelResponseBody {
	s.Desktops = v
	return s
}

func (s *ListGlobalDesktopRuleRelResponseBody) SetHttpStatusCode(v int32) *ListGlobalDesktopRuleRelResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *ListGlobalDesktopRuleRelResponseBody) SetMessage(v string) *ListGlobalDesktopRuleRelResponseBody {
	s.Message = &v
	return s
}

func (s *ListGlobalDesktopRuleRelResponseBody) SetPageNumber(v int32) *ListGlobalDesktopRuleRelResponseBody {
	s.PageNumber = &v
	return s
}

func (s *ListGlobalDesktopRuleRelResponseBody) SetPageSize(v int32) *ListGlobalDesktopRuleRelResponseBody {
	s.PageSize = &v
	return s
}

func (s *ListGlobalDesktopRuleRelResponseBody) SetRequestId(v string) *ListGlobalDesktopRuleRelResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListGlobalDesktopRuleRelResponseBody) SetSuccess(v bool) *ListGlobalDesktopRuleRelResponseBody {
	s.Success = &v
	return s
}

func (s *ListGlobalDesktopRuleRelResponseBody) SetTotalCount(v int64) *ListGlobalDesktopRuleRelResponseBody {
	s.TotalCount = &v
	return s
}

func (s *ListGlobalDesktopRuleRelResponseBody) Validate() error {
	if s.Desktops != nil {
		for _, item := range s.Desktops {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListGlobalDesktopRuleRelResponseBodyDesktops struct {
	// The binding status.
	//
	// example:
	//
	// binding
	BindStatus *string `json:"BindStatus,omitempty" xml:"BindStatus,omitempty"`
	// Indicates whether the cloud desktop can be operated.
	//
	// example:
	//
	// true
	CanOperate *bool `json:"CanOperate,omitempty" xml:"CanOperate,omitempty"`
	// The number of vCPUs.
	//
	// example:
	//
	// 2
	Cpu *int32 `json:"Cpu,omitempty" xml:"Cpu,omitempty"`
	// The ID of the cloud desktop.
	//
	// example:
	//
	// ecd-gx2x1dhsmucyy****
	DesktopId *string `json:"DesktopId,omitempty" xml:"DesktopId,omitempty"`
	// The name of the cloud desktop.
	//
	// example:
	//
	// testDesktopName
	DesktopName *string `json:"DesktopName,omitempty" xml:"DesktopName,omitempty"`
	// The status of the cloud desktop.
	//
	// example:
	//
	// Running
	DesktopStatus *string `json:"DesktopStatus,omitempty" xml:"DesktopStatus,omitempty"`
	// The GPU memory of the cloud desktop.
	//
	// example:
	//
	// 1
	GpuMemory *int32 `json:"GpuMemory,omitempty" xml:"GpuMemory,omitempty"`
	// The memory of the cloud desktop.
	//
	// example:
	//
	// 4096
	Memory *int32 `json:"Memory,omitempty" xml:"Memory,omitempty"`
	// The type of the operating system.
	//
	// example:
	//
	// Windows
	OsType *string `json:"OsType,omitempty" xml:"OsType,omitempty"`
	// The region ID.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The ID of the WUYING resource group.
	//
	// example:
	//
	// rg-bh5od1ed4or2z****
	ResourceGroupId *string `json:"ResourceGroupId,omitempty" xml:"ResourceGroupId,omitempty"`
	// The name of the resource group.
	//
	// example:
	//
	// resource
	ResourceGroupName *string `json:"ResourceGroupName,omitempty" xml:"ResourceGroupName,omitempty"`
}

func (s ListGlobalDesktopRuleRelResponseBodyDesktops) String() string {
	return dara.Prettify(s)
}

func (s ListGlobalDesktopRuleRelResponseBodyDesktops) GoString() string {
	return s.String()
}

func (s *ListGlobalDesktopRuleRelResponseBodyDesktops) GetBindStatus() *string {
	return s.BindStatus
}

func (s *ListGlobalDesktopRuleRelResponseBodyDesktops) GetCanOperate() *bool {
	return s.CanOperate
}

func (s *ListGlobalDesktopRuleRelResponseBodyDesktops) GetCpu() *int32 {
	return s.Cpu
}

func (s *ListGlobalDesktopRuleRelResponseBodyDesktops) GetDesktopId() *string {
	return s.DesktopId
}

func (s *ListGlobalDesktopRuleRelResponseBodyDesktops) GetDesktopName() *string {
	return s.DesktopName
}

func (s *ListGlobalDesktopRuleRelResponseBodyDesktops) GetDesktopStatus() *string {
	return s.DesktopStatus
}

func (s *ListGlobalDesktopRuleRelResponseBodyDesktops) GetGpuMemory() *int32 {
	return s.GpuMemory
}

func (s *ListGlobalDesktopRuleRelResponseBodyDesktops) GetMemory() *int32 {
	return s.Memory
}

func (s *ListGlobalDesktopRuleRelResponseBodyDesktops) GetOsType() *string {
	return s.OsType
}

func (s *ListGlobalDesktopRuleRelResponseBodyDesktops) GetRegionId() *string {
	return s.RegionId
}

func (s *ListGlobalDesktopRuleRelResponseBodyDesktops) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *ListGlobalDesktopRuleRelResponseBodyDesktops) GetResourceGroupName() *string {
	return s.ResourceGroupName
}

func (s *ListGlobalDesktopRuleRelResponseBodyDesktops) SetBindStatus(v string) *ListGlobalDesktopRuleRelResponseBodyDesktops {
	s.BindStatus = &v
	return s
}

func (s *ListGlobalDesktopRuleRelResponseBodyDesktops) SetCanOperate(v bool) *ListGlobalDesktopRuleRelResponseBodyDesktops {
	s.CanOperate = &v
	return s
}

func (s *ListGlobalDesktopRuleRelResponseBodyDesktops) SetCpu(v int32) *ListGlobalDesktopRuleRelResponseBodyDesktops {
	s.Cpu = &v
	return s
}

func (s *ListGlobalDesktopRuleRelResponseBodyDesktops) SetDesktopId(v string) *ListGlobalDesktopRuleRelResponseBodyDesktops {
	s.DesktopId = &v
	return s
}

func (s *ListGlobalDesktopRuleRelResponseBodyDesktops) SetDesktopName(v string) *ListGlobalDesktopRuleRelResponseBodyDesktops {
	s.DesktopName = &v
	return s
}

func (s *ListGlobalDesktopRuleRelResponseBodyDesktops) SetDesktopStatus(v string) *ListGlobalDesktopRuleRelResponseBodyDesktops {
	s.DesktopStatus = &v
	return s
}

func (s *ListGlobalDesktopRuleRelResponseBodyDesktops) SetGpuMemory(v int32) *ListGlobalDesktopRuleRelResponseBodyDesktops {
	s.GpuMemory = &v
	return s
}

func (s *ListGlobalDesktopRuleRelResponseBodyDesktops) SetMemory(v int32) *ListGlobalDesktopRuleRelResponseBodyDesktops {
	s.Memory = &v
	return s
}

func (s *ListGlobalDesktopRuleRelResponseBodyDesktops) SetOsType(v string) *ListGlobalDesktopRuleRelResponseBodyDesktops {
	s.OsType = &v
	return s
}

func (s *ListGlobalDesktopRuleRelResponseBodyDesktops) SetRegionId(v string) *ListGlobalDesktopRuleRelResponseBodyDesktops {
	s.RegionId = &v
	return s
}

func (s *ListGlobalDesktopRuleRelResponseBodyDesktops) SetResourceGroupId(v string) *ListGlobalDesktopRuleRelResponseBodyDesktops {
	s.ResourceGroupId = &v
	return s
}

func (s *ListGlobalDesktopRuleRelResponseBodyDesktops) SetResourceGroupName(v string) *ListGlobalDesktopRuleRelResponseBodyDesktops {
	s.ResourceGroupName = &v
	return s
}

func (s *ListGlobalDesktopRuleRelResponseBodyDesktops) Validate() error {
	return dara.Validate(s)
}

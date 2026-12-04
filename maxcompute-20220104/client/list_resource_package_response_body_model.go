// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListResourcePackageResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v []*ListResourcePackageResponseBodyData) *ListResourcePackageResponseBody
	GetData() []*ListResourcePackageResponseBodyData
	SetErrorCode(v string) *ListResourcePackageResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *ListResourcePackageResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *ListResourcePackageResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *ListResourcePackageResponseBody
	GetRequestId() *string
}

type ListResourcePackageResponseBody struct {
	// The list of resource plans that belong to the current account.
	Data []*ListResourcePackageResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Repeated"`
	// The error code returned when the call fails.
	//
	// example:
	//
	// INTERNAL_SERVER_ERROR
	ErrorCode *string `json:"errorCode,omitempty" xml:"errorCode,omitempty"`
	// The error message returned when the call fails.
	//
	// example:
	//
	// Internal Server Error
	ErrorMsg *string `json:"errorMsg,omitempty" xml:"errorMsg,omitempty"`
	// The HTTP status code of the error response.
	//
	// example:
	//
	// 500
	HttpCode *int32 `json:"httpCode,omitempty" xml:"httpCode,omitempty"`
	// The ID of the request. You can use the request ID to query request logs and troubleshoot issues.
	//
	// example:
	//
	// A9E5C7F4-42AC-4FFA-9019-B6B2B57983EF
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s ListResourcePackageResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListResourcePackageResponseBody) GoString() string {
	return s.String()
}

func (s *ListResourcePackageResponseBody) GetData() []*ListResourcePackageResponseBodyData {
	return s.Data
}

func (s *ListResourcePackageResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *ListResourcePackageResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *ListResourcePackageResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *ListResourcePackageResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListResourcePackageResponseBody) SetData(v []*ListResourcePackageResponseBodyData) *ListResourcePackageResponseBody {
	s.Data = v
	return s
}

func (s *ListResourcePackageResponseBody) SetErrorCode(v string) *ListResourcePackageResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *ListResourcePackageResponseBody) SetErrorMsg(v string) *ListResourcePackageResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *ListResourcePackageResponseBody) SetHttpCode(v int32) *ListResourcePackageResponseBody {
	s.HttpCode = &v
	return s
}

func (s *ListResourcePackageResponseBody) SetRequestId(v string) *ListResourcePackageResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListResourcePackageResponseBody) Validate() error {
	if s.Data != nil {
		for _, item := range s.Data {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListResourcePackageResponseBodyData struct {
	// The commodity code of the instance.
	//
	// example:
	//
	// odps_storage_dp_cn
	CommodityCode *string `json:"commodityCode,omitempty" xml:"commodityCode,omitempty"`
	// The time when the instance was created or took effect. The value is a UNIX timestamp in milliseconds.
	//
	// example:
	//
	// 1793520000000
	CreateTime *int64 `json:"createTime,omitempty" xml:"createTime,omitempty"`
	// The time when the instance expires. The value is a UNIX timestamp in milliseconds.
	//
	// example:
	//
	// 1796112000000
	ExpireDate *int64 `json:"expireDate,omitempty" xml:"expireDate,omitempty"`
	// The ID of the commodity instance.
	//
	// example:
	//
	// example_instance_001
	InstanceId *string `json:"instanceId,omitempty" xml:"instanceId,omitempty"`
	// The status of the commodity instance. A value of NORMAL indicates that the instance is normal.
	//
	// example:
	//
	// NORMAL
	InstanceStatus *string `json:"instanceStatus,omitempty" xml:"instanceStatus,omitempty"`
	// The region ID of the resource plan. This field may be omitted in the current API operation.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"regionId,omitempty" xml:"regionId,omitempty"`
	// The specification code of the commodity to which the instance belongs.
	//
	// example:
	//
	// OdpsPlusStandardPackage
	SpecCode *string `json:"specCode,omitempty" xml:"specCode,omitempty"`
}

func (s ListResourcePackageResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListResourcePackageResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListResourcePackageResponseBodyData) GetCommodityCode() *string {
	return s.CommodityCode
}

func (s *ListResourcePackageResponseBodyData) GetCreateTime() *int64 {
	return s.CreateTime
}

func (s *ListResourcePackageResponseBodyData) GetExpireDate() *int64 {
	return s.ExpireDate
}

func (s *ListResourcePackageResponseBodyData) GetInstanceId() *string {
	return s.InstanceId
}

func (s *ListResourcePackageResponseBodyData) GetInstanceStatus() *string {
	return s.InstanceStatus
}

func (s *ListResourcePackageResponseBodyData) GetRegionId() *string {
	return s.RegionId
}

func (s *ListResourcePackageResponseBodyData) GetSpecCode() *string {
	return s.SpecCode
}

func (s *ListResourcePackageResponseBodyData) SetCommodityCode(v string) *ListResourcePackageResponseBodyData {
	s.CommodityCode = &v
	return s
}

func (s *ListResourcePackageResponseBodyData) SetCreateTime(v int64) *ListResourcePackageResponseBodyData {
	s.CreateTime = &v
	return s
}

func (s *ListResourcePackageResponseBodyData) SetExpireDate(v int64) *ListResourcePackageResponseBodyData {
	s.ExpireDate = &v
	return s
}

func (s *ListResourcePackageResponseBodyData) SetInstanceId(v string) *ListResourcePackageResponseBodyData {
	s.InstanceId = &v
	return s
}

func (s *ListResourcePackageResponseBodyData) SetInstanceStatus(v string) *ListResourcePackageResponseBodyData {
	s.InstanceStatus = &v
	return s
}

func (s *ListResourcePackageResponseBodyData) SetRegionId(v string) *ListResourcePackageResponseBodyData {
	s.RegionId = &v
	return s
}

func (s *ListResourcePackageResponseBodyData) SetSpecCode(v string) *ListResourcePackageResponseBodyData {
	s.SpecCode = &v
	return s
}

func (s *ListResourcePackageResponseBodyData) Validate() error {
	return dara.Validate(s)
}

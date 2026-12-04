// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListUserResourceResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v []*ListUserResourceResponseBodyData) *ListUserResourceResponseBody
	GetData() []*ListUserResourceResponseBodyData
	SetErrorCode(v string) *ListUserResourceResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *ListUserResourceResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *ListUserResourceResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *ListUserResourceResponseBody
	GetRequestId() *string
}

type ListUserResourceResponseBody struct {
	// The list of user resources that meet the filter conditions.
	Data []*ListUserResourceResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Repeated"`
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
	// The ID of the request. You can use the request ID to query request logs and troubleshoot errors.
	//
	// example:
	//
	// A9E5C7F4-42AC-4FFA-9019-B6B2B57983EF
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s ListUserResourceResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListUserResourceResponseBody) GoString() string {
	return s.String()
}

func (s *ListUserResourceResponseBody) GetData() []*ListUserResourceResponseBodyData {
	return s.Data
}

func (s *ListUserResourceResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *ListUserResourceResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *ListUserResourceResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *ListUserResourceResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListUserResourceResponseBody) SetData(v []*ListUserResourceResponseBodyData) *ListUserResourceResponseBody {
	s.Data = v
	return s
}

func (s *ListUserResourceResponseBody) SetErrorCode(v string) *ListUserResourceResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *ListUserResourceResponseBody) SetErrorMsg(v string) *ListUserResourceResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *ListUserResourceResponseBody) SetHttpCode(v int32) *ListUserResourceResponseBody {
	s.HttpCode = &v
	return s
}

func (s *ListUserResourceResponseBody) SetRequestId(v string) *ListUserResourceResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListUserResourceResponseBody) Validate() error {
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

type ListUserResourceResponseBodyData struct {
	// The code of the commodity to which the instance belongs.
	//
	// example:
	//
	// odps_MaxAgent_public_cn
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
	// The ID of the region where the resource resides.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"regionId,omitempty" xml:"regionId,omitempty"`
	// The specification code of the commodity to which the instance belongs.
	//
	// example:
	//
	// OdpsStandard
	SpecCode *string `json:"specCode,omitempty" xml:"specCode,omitempty"`
}

func (s ListUserResourceResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListUserResourceResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListUserResourceResponseBodyData) GetCommodityCode() *string {
	return s.CommodityCode
}

func (s *ListUserResourceResponseBodyData) GetCreateTime() *int64 {
	return s.CreateTime
}

func (s *ListUserResourceResponseBodyData) GetExpireDate() *int64 {
	return s.ExpireDate
}

func (s *ListUserResourceResponseBodyData) GetInstanceId() *string {
	return s.InstanceId
}

func (s *ListUserResourceResponseBodyData) GetInstanceStatus() *string {
	return s.InstanceStatus
}

func (s *ListUserResourceResponseBodyData) GetRegionId() *string {
	return s.RegionId
}

func (s *ListUserResourceResponseBodyData) GetSpecCode() *string {
	return s.SpecCode
}

func (s *ListUserResourceResponseBodyData) SetCommodityCode(v string) *ListUserResourceResponseBodyData {
	s.CommodityCode = &v
	return s
}

func (s *ListUserResourceResponseBodyData) SetCreateTime(v int64) *ListUserResourceResponseBodyData {
	s.CreateTime = &v
	return s
}

func (s *ListUserResourceResponseBodyData) SetExpireDate(v int64) *ListUserResourceResponseBodyData {
	s.ExpireDate = &v
	return s
}

func (s *ListUserResourceResponseBodyData) SetInstanceId(v string) *ListUserResourceResponseBodyData {
	s.InstanceId = &v
	return s
}

func (s *ListUserResourceResponseBodyData) SetInstanceStatus(v string) *ListUserResourceResponseBodyData {
	s.InstanceStatus = &v
	return s
}

func (s *ListUserResourceResponseBodyData) SetRegionId(v string) *ListUserResourceResponseBodyData {
	s.RegionId = &v
	return s
}

func (s *ListUserResourceResponseBodyData) SetSpecCode(v string) *ListUserResourceResponseBodyData {
	s.SpecCode = &v
	return s
}

func (s *ListUserResourceResponseBodyData) Validate() error {
	return dara.Validate(s)
}

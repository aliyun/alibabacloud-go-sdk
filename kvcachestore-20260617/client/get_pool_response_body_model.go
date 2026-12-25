// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetPoolResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetPool(v *GetPoolResponseBodyPool) *GetPoolResponseBody
	GetPool() *GetPoolResponseBodyPool
	SetRequestId(v string) *GetPoolResponseBody
	GetRequestId() *string
}

type GetPoolResponseBody struct {
	// The pool details.
	Pool *GetPoolResponseBodyPool `json:"Pool,omitempty" xml:"Pool,omitempty" type:"Struct"`
	// The request ID.
	//
	// example:
	//
	// request-id-xxx
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s GetPoolResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetPoolResponseBody) GoString() string {
	return s.String()
}

func (s *GetPoolResponseBody) GetPool() *GetPoolResponseBodyPool {
	return s.Pool
}

func (s *GetPoolResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetPoolResponseBody) SetPool(v *GetPoolResponseBodyPool) *GetPoolResponseBody {
	s.Pool = v
	return s
}

func (s *GetPoolResponseBody) SetRequestId(v string) *GetPoolResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetPoolResponseBody) Validate() error {
	if s.Pool != nil {
		if err := s.Pool.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetPoolResponseBodyPool struct {
	// The access endpoint, which is the user-side endpoint domain name. This parameter is returned only when the access link is Active.
	//
	// example:
	//
	// ep-xxxxx.epsrv-xxxxx.cn-hangzhou.privatelink.aliyuncs.com
	AccessEndpoint *string `json:"AccessEndpoint,omitempty" xml:"AccessEndpoint,omitempty"`
	// The creation time in ISO 8601 format.
	//
	// example:
	//
	// 2026-06-18T10:00:00Z
	CreateTime *string `json:"CreateTime,omitempty" xml:"CreateTime,omitempty"`
	// The pool description.
	//
	// example:
	//
	// production g3 pool
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The list of account UIDs in the endpoint service whitelist.
	EndpointServiceWhitelist []*string `json:"EndpointServiceWhitelist,omitempty" xml:"EndpointServiceWhitelist,omitempty" type:"Repeated"`
	// The pool name.
	//
	// example:
	//
	// production-pool
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// Pool ID
	//
	// example:
	//
	// kvcs-pool-xxx
	PoolId *string `json:"PoolId,omitempty" xml:"PoolId,omitempty"`
	// The region ID.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The pool status. Valid values: Creating, Created, Stopping, Stopped, Resuming, and Deleting.
	//
	// example:
	//
	// Created
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The zone ID.
	//
	// example:
	//
	// cn-hangzhou-a
	ZoneId *string `json:"ZoneId,omitempty" xml:"ZoneId,omitempty"`
}

func (s GetPoolResponseBodyPool) String() string {
	return dara.Prettify(s)
}

func (s GetPoolResponseBodyPool) GoString() string {
	return s.String()
}

func (s *GetPoolResponseBodyPool) GetAccessEndpoint() *string {
	return s.AccessEndpoint
}

func (s *GetPoolResponseBodyPool) GetCreateTime() *string {
	return s.CreateTime
}

func (s *GetPoolResponseBodyPool) GetDescription() *string {
	return s.Description
}

func (s *GetPoolResponseBodyPool) GetEndpointServiceWhitelist() []*string {
	return s.EndpointServiceWhitelist
}

func (s *GetPoolResponseBodyPool) GetName() *string {
	return s.Name
}

func (s *GetPoolResponseBodyPool) GetPoolId() *string {
	return s.PoolId
}

func (s *GetPoolResponseBodyPool) GetRegionId() *string {
	return s.RegionId
}

func (s *GetPoolResponseBodyPool) GetStatus() *string {
	return s.Status
}

func (s *GetPoolResponseBodyPool) GetZoneId() *string {
	return s.ZoneId
}

func (s *GetPoolResponseBodyPool) SetAccessEndpoint(v string) *GetPoolResponseBodyPool {
	s.AccessEndpoint = &v
	return s
}

func (s *GetPoolResponseBodyPool) SetCreateTime(v string) *GetPoolResponseBodyPool {
	s.CreateTime = &v
	return s
}

func (s *GetPoolResponseBodyPool) SetDescription(v string) *GetPoolResponseBodyPool {
	s.Description = &v
	return s
}

func (s *GetPoolResponseBodyPool) SetEndpointServiceWhitelist(v []*string) *GetPoolResponseBodyPool {
	s.EndpointServiceWhitelist = v
	return s
}

func (s *GetPoolResponseBodyPool) SetName(v string) *GetPoolResponseBodyPool {
	s.Name = &v
	return s
}

func (s *GetPoolResponseBodyPool) SetPoolId(v string) *GetPoolResponseBodyPool {
	s.PoolId = &v
	return s
}

func (s *GetPoolResponseBodyPool) SetRegionId(v string) *GetPoolResponseBodyPool {
	s.RegionId = &v
	return s
}

func (s *GetPoolResponseBodyPool) SetStatus(v string) *GetPoolResponseBodyPool {
	s.Status = &v
	return s
}

func (s *GetPoolResponseBodyPool) SetZoneId(v string) *GetPoolResponseBodyPool {
	s.ZoneId = &v
	return s
}

func (s *GetPoolResponseBodyPool) Validate() error {
	return dara.Validate(s)
}

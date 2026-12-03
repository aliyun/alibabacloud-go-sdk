// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateCacheReserveRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCacheReserveInstanceId(v string) *UpdateCacheReserveRequest
	GetCacheReserveInstanceId() *string
	SetEnable(v string) *UpdateCacheReserveRequest
	GetEnable() *string
	SetSiteId(v int64) *UpdateCacheReserveRequest
	GetSiteId() *int64
}

type UpdateCacheReserveRequest struct {
	// The ID of the cache reserve instance. The value is the instance identity returned after you purchase the cache reserve feature.
	//
	// > You must specify this parameter when Enable is set to on. If this parameter is not specified, the operation returns the InvalidParameter.Configs fault, which indicates a configuration parameter fault.
	//
	// example:
	//
	// cr_hk_123456789
	CacheReserveInstanceId *string `json:"CacheReserveInstanceId,omitempty" xml:"CacheReserveInstanceId,omitempty"`
	// Specifies whether to enable the feature. Valid values:
	//
	// - **on**: Enables the feature.
	//
	// - **off**: shutdown.
	//
	// > You must explicitly specify the Enable parameter when you invoke this operation. If this parameter is not specified, the operation returns the InvalidParameter.Configs fault, which indicates a configuration parameter fault. shutdown (off) also requires the site plan to support the cache reserve feature. If the plan does not support this feature, the operation returns the FunctionQuotaCheckFailed fault, which indicates that the current plan does not support the restricted function.
	//
	// example:
	//
	// on
	Enable *string `json:"Enable,omitempty" xml:"Enable,omitempty"`
	// The ID of the site. You can call the [ListSites](https://help.aliyun.com/document_detail/2850189.html) operation to obtain the site ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 123456****
	SiteId *int64 `json:"SiteId,omitempty" xml:"SiteId,omitempty"`
}

func (s UpdateCacheReserveRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateCacheReserveRequest) GoString() string {
	return s.String()
}

func (s *UpdateCacheReserveRequest) GetCacheReserveInstanceId() *string {
	return s.CacheReserveInstanceId
}

func (s *UpdateCacheReserveRequest) GetEnable() *string {
	return s.Enable
}

func (s *UpdateCacheReserveRequest) GetSiteId() *int64 {
	return s.SiteId
}

func (s *UpdateCacheReserveRequest) SetCacheReserveInstanceId(v string) *UpdateCacheReserveRequest {
	s.CacheReserveInstanceId = &v
	return s
}

func (s *UpdateCacheReserveRequest) SetEnable(v string) *UpdateCacheReserveRequest {
	s.Enable = &v
	return s
}

func (s *UpdateCacheReserveRequest) SetSiteId(v int64) *UpdateCacheReserveRequest {
	s.SiteId = &v
	return s
}

func (s *UpdateCacheReserveRequest) Validate() error {
	return dara.Validate(s)
}

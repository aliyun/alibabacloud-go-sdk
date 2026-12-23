// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateIspFlushCacheInstanceConfigRequest interface {
	dara.Model
	String() string
	GoString() string
	SetInstanceId(v string) *UpdateIspFlushCacheInstanceConfigRequest
	GetInstanceId() *string
	SetInstanceName(v string) *UpdateIspFlushCacheInstanceConfigRequest
	GetInstanceName() *string
	SetLang(v string) *UpdateIspFlushCacheInstanceConfigRequest
	GetLang() *string
}

type UpdateIspFlushCacheInstanceConfigRequest struct {
	// The ID of the cache refresh instance to modify.
	//
	// This parameter is required.
	//
	// example:
	//
	// instance-123
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The new name of the instance.
	//
	// This parameter is required.
	//
	// example:
	//
	// updated-name
	InstanceName *string `json:"InstanceName,omitempty" xml:"InstanceName,omitempty"`
	// The language of the response. Valid values: zh: Chinese, en: English.
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
}

func (s UpdateIspFlushCacheInstanceConfigRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateIspFlushCacheInstanceConfigRequest) GoString() string {
	return s.String()
}

func (s *UpdateIspFlushCacheInstanceConfigRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *UpdateIspFlushCacheInstanceConfigRequest) GetInstanceName() *string {
	return s.InstanceName
}

func (s *UpdateIspFlushCacheInstanceConfigRequest) GetLang() *string {
	return s.Lang
}

func (s *UpdateIspFlushCacheInstanceConfigRequest) SetInstanceId(v string) *UpdateIspFlushCacheInstanceConfigRequest {
	s.InstanceId = &v
	return s
}

func (s *UpdateIspFlushCacheInstanceConfigRequest) SetInstanceName(v string) *UpdateIspFlushCacheInstanceConfigRequest {
	s.InstanceName = &v
	return s
}

func (s *UpdateIspFlushCacheInstanceConfigRequest) SetLang(v string) *UpdateIspFlushCacheInstanceConfigRequest {
	s.Lang = &v
	return s
}

func (s *UpdateIspFlushCacheInstanceConfigRequest) Validate() error {
	return dara.Validate(s)
}

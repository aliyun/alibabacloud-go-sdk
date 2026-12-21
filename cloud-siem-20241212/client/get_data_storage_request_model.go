// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetDataStorageRequest interface {
	dara.Model
	String() string
	GoString() string
	SetLang(v string) *GetDataStorageRequest
	GetLang() *string
	SetRegionId(v string) *GetDataStorageRequest
	GetRegionId() *string
	SetRoleFor(v int64) *GetDataStorageRequest
	GetRoleFor() *int64
	SetWithAutoKeyDetect(v bool) *GetDataStorageRequest
	GetWithAutoKeyDetect() *bool
}

type GetDataStorageRequest struct {
	// The language of the returned message. Valid values:
	//
	// - **zh*	- (default): Chinese.
	//
	// - **en**: English.
	//
	// Note: This parameter is required in actual calls. If it is not provided, the service returns a 400 error "The specified Lang can not be empty.". Explicitly pass the language code.
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The region where the data management center for threat analysis is located. Select the region of the management center based on the region where your assets are located. Valid values:
	//
	// - cn-hangzhou: The assets are located in the Chinese mainland.
	//
	// - ap-southeast-1: The assets are located outside the Chinese mainland.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The ID of the user whose perspective the administrator assumes.
	//
	// example:
	//
	// 113091674488****
	RoleFor *int64 `json:"RoleFor,omitempty" xml:"RoleFor,omitempty"`
	// Specifies whether to query the status of the automatic discovery index for the Logstore. By default, this is not queried. If set to true, the switch status of Security Center native logs and standardized Logstores is queried.
	WithAutoKeyDetect *bool `json:"WithAutoKeyDetect,omitempty" xml:"WithAutoKeyDetect,omitempty"`
}

func (s GetDataStorageRequest) String() string {
	return dara.Prettify(s)
}

func (s GetDataStorageRequest) GoString() string {
	return s.String()
}

func (s *GetDataStorageRequest) GetLang() *string {
	return s.Lang
}

func (s *GetDataStorageRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *GetDataStorageRequest) GetRoleFor() *int64 {
	return s.RoleFor
}

func (s *GetDataStorageRequest) GetWithAutoKeyDetect() *bool {
	return s.WithAutoKeyDetect
}

func (s *GetDataStorageRequest) SetLang(v string) *GetDataStorageRequest {
	s.Lang = &v
	return s
}

func (s *GetDataStorageRequest) SetRegionId(v string) *GetDataStorageRequest {
	s.RegionId = &v
	return s
}

func (s *GetDataStorageRequest) SetRoleFor(v int64) *GetDataStorageRequest {
	s.RoleFor = &v
	return s
}

func (s *GetDataStorageRequest) SetWithAutoKeyDetect(v bool) *GetDataStorageRequest {
	s.WithAutoKeyDetect = &v
	return s
}

func (s *GetDataStorageRequest) Validate() error {
	return dara.Validate(s)
}

// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateAutoMvProjectRequest interface {
	dara.Model
	String() string
	GoString() string
	SetEnable(v bool) *UpdateAutoMvProjectRequest
	GetEnable() *bool
	SetStorageSize(v int64) *UpdateAutoMvProjectRequest
	GetStorageSize() *int64
}

type UpdateAutoMvProjectRequest struct {
	// Specifies whether to enable automatic materialized views. Default value: false, which indicates that automatic materialized views are disabled.
	Enable *bool `json:"enable,omitempty" xml:"enable,omitempty"`
	// The storage quota for automatic materialized views, in GB. If this parameter is omitted or set to -1, the existing quota is not adjusted.
	//
	// example:
	//
	// 100
	StorageSize *int64 `json:"storageSize,omitempty" xml:"storageSize,omitempty"`
}

func (s UpdateAutoMvProjectRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateAutoMvProjectRequest) GoString() string {
	return s.String()
}

func (s *UpdateAutoMvProjectRequest) GetEnable() *bool {
	return s.Enable
}

func (s *UpdateAutoMvProjectRequest) GetStorageSize() *int64 {
	return s.StorageSize
}

func (s *UpdateAutoMvProjectRequest) SetEnable(v bool) *UpdateAutoMvProjectRequest {
	s.Enable = &v
	return s
}

func (s *UpdateAutoMvProjectRequest) SetStorageSize(v int64) *UpdateAutoMvProjectRequest {
	s.StorageSize = &v
	return s
}

func (s *UpdateAutoMvProjectRequest) Validate() error {
	return dara.Validate(s)
}

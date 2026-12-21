// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAssetCleanConfigRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *ListAssetCleanConfigRequest
	GetResourceDirectoryAccountId() *int64
}

type ListAssetCleanConfigRequest struct {
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s ListAssetCleanConfigRequest) String() string {
	return dara.Prettify(s)
}

func (s ListAssetCleanConfigRequest) GoString() string {
	return s.String()
}

func (s *ListAssetCleanConfigRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *ListAssetCleanConfigRequest) SetResourceDirectoryAccountId(v int64) *ListAssetCleanConfigRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *ListAssetCleanConfigRequest) Validate() error {
	return dara.Validate(s)
}

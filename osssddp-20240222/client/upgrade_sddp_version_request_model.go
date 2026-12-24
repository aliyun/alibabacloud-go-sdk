// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpgradeSddpVersionRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientToken(v string) *UpgradeSddpVersionRequest
	GetClientToken() *string
	SetOssVersion(v int32) *UpgradeSddpVersionRequest
	GetOssVersion() *int32
}

type UpgradeSddpVersionRequest struct {
	// The idempotency parameter. **[Deprecated]**
	//
	// example:
	//
	// -
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// The version number to upgrade to.
	//
	// example:
	//
	// 1
	OssVersion *int32 `json:"OssVersion,omitempty" xml:"OssVersion,omitempty"`
}

func (s UpgradeSddpVersionRequest) String() string {
	return dara.Prettify(s)
}

func (s UpgradeSddpVersionRequest) GoString() string {
	return s.String()
}

func (s *UpgradeSddpVersionRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *UpgradeSddpVersionRequest) GetOssVersion() *int32 {
	return s.OssVersion
}

func (s *UpgradeSddpVersionRequest) SetClientToken(v string) *UpgradeSddpVersionRequest {
	s.ClientToken = &v
	return s
}

func (s *UpgradeSddpVersionRequest) SetOssVersion(v int32) *UpgradeSddpVersionRequest {
	s.OssVersion = &v
	return s
}

func (s *UpgradeSddpVersionRequest) Validate() error {
	return dara.Validate(s)
}

// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpgradeSddpVersionResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetContent(v string) *UpgradeSddpVersionResponseBody
	GetContent() *string
	SetRequestId(v string) *UpgradeSddpVersionResponseBody
	GetRequestId() *string
}

type UpgradeSddpVersionResponseBody struct {
	// The Sensitive Data Discovery and Protection version number.
	//
	// example:
	//
	// 1
	Content *string `json:"Content,omitempty" xml:"Content,omitempty"`
	// The request ID.
	//
	// example:
	//
	// A0173970-0B6E-5C21-82B3-EBDFEA9E2946
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s UpgradeSddpVersionResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpgradeSddpVersionResponseBody) GoString() string {
	return s.String()
}

func (s *UpgradeSddpVersionResponseBody) GetContent() *string {
	return s.Content
}

func (s *UpgradeSddpVersionResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpgradeSddpVersionResponseBody) SetContent(v string) *UpgradeSddpVersionResponseBody {
	s.Content = &v
	return s
}

func (s *UpgradeSddpVersionResponseBody) SetRequestId(v string) *UpgradeSddpVersionResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpgradeSddpVersionResponseBody) Validate() error {
	return dara.Validate(s)
}

// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyP2pDesktopEgressModeResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *ModifyP2pDesktopEgressModeResponseBody
	GetRequestId() *string
}

type ModifyP2pDesktopEgressModeResponseBody struct {
	// Id of the request
	//
	// example:
	//
	// 54925266-5f6c-4817-a004-094afcbc5e53
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s ModifyP2pDesktopEgressModeResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ModifyP2pDesktopEgressModeResponseBody) GoString() string {
	return s.String()
}

func (s *ModifyP2pDesktopEgressModeResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ModifyP2pDesktopEgressModeResponseBody) SetRequestId(v string) *ModifyP2pDesktopEgressModeResponseBody {
	s.RequestId = &v
	return s
}

func (s *ModifyP2pDesktopEgressModeResponseBody) Validate() error {
	return dara.Validate(s)
}

// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyLangfuseLoginSettingsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *ModifyLangfuseLoginSettingsResponseBody
	GetRequestId() *string
}

type ModifyLangfuseLoginSettingsResponseBody struct {
	// The request ID.
	//
	// example:
	//
	// F5178C10-1407-4987-9133-DE4DC9119F75
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s ModifyLangfuseLoginSettingsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ModifyLangfuseLoginSettingsResponseBody) GoString() string {
	return s.String()
}

func (s *ModifyLangfuseLoginSettingsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ModifyLangfuseLoginSettingsResponseBody) SetRequestId(v string) *ModifyLangfuseLoginSettingsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ModifyLangfuseLoginSettingsResponseBody) Validate() error {
	return dara.Validate(s)
}

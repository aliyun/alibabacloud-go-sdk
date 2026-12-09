// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateNacosSkillScopeResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *UpdateNacosSkillScopeResponseBody
	GetRequestId() *string
}

type UpdateNacosSkillScopeResponseBody struct {
	// The unique identifier of the request, used for troubleshooting.
	//
	// example:
	//
	// 01A21B08-663F-5E4E-9991-2F66F28D3703
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s UpdateNacosSkillScopeResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateNacosSkillScopeResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateNacosSkillScopeResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpdateNacosSkillScopeResponseBody) SetRequestId(v string) *UpdateNacosSkillScopeResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpdateNacosSkillScopeResponseBody) Validate() error {
	return dara.Validate(s)
}

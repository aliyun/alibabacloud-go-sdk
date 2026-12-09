// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iOfflineNacosSkillResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *OfflineNacosSkillResponseBody
	GetRequestId() *string
}

type OfflineNacosSkillResponseBody struct {
	// The unique identifier of the request, which is used for troubleshooting.
	//
	// example:
	//
	// 01A21B08-0DD9-56B1-8946-3A0BB16A113E
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s OfflineNacosSkillResponseBody) String() string {
	return dara.Prettify(s)
}

func (s OfflineNacosSkillResponseBody) GoString() string {
	return s.String()
}

func (s *OfflineNacosSkillResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *OfflineNacosSkillResponseBody) SetRequestId(v string) *OfflineNacosSkillResponseBody {
	s.RequestId = &v
	return s
}

func (s *OfflineNacosSkillResponseBody) Validate() error {
	return dara.Validate(s)
}

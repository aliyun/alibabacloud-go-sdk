// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyInstancesSSLResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetInstanceNames(v []*string) *ModifyInstancesSSLResponseBody
	GetInstanceNames() []*string
	SetRequestId(v string) *ModifyInstancesSSLResponseBody
	GetRequestId() *string
	SetSSLExpiredTime(v string) *ModifyInstancesSSLResponseBody
	GetSSLExpiredTime() *string
}

type ModifyInstancesSSLResponseBody struct {
	// The instance ID list of the AI applications that were successfully modified.
	//
	// example:
	//
	// [
	//
	//     "ra-supabase-xxx",
	//
	//     "ra-supabase-xxx"
	//
	//   ]
	InstanceNames []*string `json:"InstanceNames,omitempty" xml:"InstanceNames,omitempty" type:"Repeated"`
	// The request ID.
	//
	// example:
	//
	// 32DEFB4A-xxxx-ADD5-918E4FD7AB8C
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The expiration time of the custom SSL certificate. The time is in the yyyy-MM-dd HH:mm:ss format and displayed in the UTC+8 time zone.
	//
	// example:
	//
	// 2027-12-31 23:59:59
	SSLExpiredTime *string `json:"SSLExpiredTime,omitempty" xml:"SSLExpiredTime,omitempty"`
}

func (s ModifyInstancesSSLResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ModifyInstancesSSLResponseBody) GoString() string {
	return s.String()
}

func (s *ModifyInstancesSSLResponseBody) GetInstanceNames() []*string {
	return s.InstanceNames
}

func (s *ModifyInstancesSSLResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ModifyInstancesSSLResponseBody) GetSSLExpiredTime() *string {
	return s.SSLExpiredTime
}

func (s *ModifyInstancesSSLResponseBody) SetInstanceNames(v []*string) *ModifyInstancesSSLResponseBody {
	s.InstanceNames = v
	return s
}

func (s *ModifyInstancesSSLResponseBody) SetRequestId(v string) *ModifyInstancesSSLResponseBody {
	s.RequestId = &v
	return s
}

func (s *ModifyInstancesSSLResponseBody) SetSSLExpiredTime(v string) *ModifyInstancesSSLResponseBody {
	s.SSLExpiredTime = &v
	return s
}

func (s *ModifyInstancesSSLResponseBody) Validate() error {
	return dara.Validate(s)
}

// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iBindEnterpriseSnapshotPolicyResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *BindEnterpriseSnapshotPolicyResponseBody
	GetRequestId() *string
}

type BindEnterpriseSnapshotPolicyResponseBody struct {
	// The ID of the request.
	//
	// example:
	//
	// D763F3A9-EB16-5E85-BFD5-AA9E07D18CB9
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s BindEnterpriseSnapshotPolicyResponseBody) String() string {
	return dara.Prettify(s)
}

func (s BindEnterpriseSnapshotPolicyResponseBody) GoString() string {
	return s.String()
}

func (s *BindEnterpriseSnapshotPolicyResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *BindEnterpriseSnapshotPolicyResponseBody) SetRequestId(v string) *BindEnterpriseSnapshotPolicyResponseBody {
	s.RequestId = &v
	return s
}

func (s *BindEnterpriseSnapshotPolicyResponseBody) Validate() error {
	return dara.Validate(s)
}

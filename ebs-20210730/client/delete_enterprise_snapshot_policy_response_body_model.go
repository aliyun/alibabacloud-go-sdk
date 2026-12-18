// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteEnterpriseSnapshotPolicyResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *DeleteEnterpriseSnapshotPolicyResponseBody
	GetRequestId() *string
}

type DeleteEnterpriseSnapshotPolicyResponseBody struct {
	// The ID of the request.
	//
	// example:
	//
	// 4E0B2B4F-895E-4AD8-9278-9B55A21C3B70
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s DeleteEnterpriseSnapshotPolicyResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DeleteEnterpriseSnapshotPolicyResponseBody) GoString() string {
	return s.String()
}

func (s *DeleteEnterpriseSnapshotPolicyResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DeleteEnterpriseSnapshotPolicyResponseBody) SetRequestId(v string) *DeleteEnterpriseSnapshotPolicyResponseBody {
	s.RequestId = &v
	return s
}

func (s *DeleteEnterpriseSnapshotPolicyResponseBody) Validate() error {
	return dara.Validate(s)
}

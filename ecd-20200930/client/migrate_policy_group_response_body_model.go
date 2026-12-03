// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iMigratePolicyGroupResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *MigratePolicyGroupResponseBody
	GetRequestId() *string
}

type MigratePolicyGroupResponseBody struct {
	// The ID of the request.
	//
	// example:
	//
	// A87DBB05-653A-5E4B-B72B-5F4A1E07****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s MigratePolicyGroupResponseBody) String() string {
	return dara.Prettify(s)
}

func (s MigratePolicyGroupResponseBody) GoString() string {
	return s.String()
}

func (s *MigratePolicyGroupResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *MigratePolicyGroupResponseBody) SetRequestId(v string) *MigratePolicyGroupResponseBody {
	s.RequestId = &v
	return s
}

func (s *MigratePolicyGroupResponseBody) Validate() error {
	return dara.Validate(s)
}

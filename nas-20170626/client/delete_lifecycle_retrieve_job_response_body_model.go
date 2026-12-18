// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteLifecycleRetrieveJobResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *DeleteLifecycleRetrieveJobResponseBody
	GetRequestId() *string
}

type DeleteLifecycleRetrieveJobResponseBody struct {
	// The ID of the request.
	//
	// example:
	//
	// BC7C825C-5F65-4B56-BEF6-98C56C7C****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s DeleteLifecycleRetrieveJobResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DeleteLifecycleRetrieveJobResponseBody) GoString() string {
	return s.String()
}

func (s *DeleteLifecycleRetrieveJobResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DeleteLifecycleRetrieveJobResponseBody) SetRequestId(v string) *DeleteLifecycleRetrieveJobResponseBody {
	s.RequestId = &v
	return s
}

func (s *DeleteLifecycleRetrieveJobResponseBody) Validate() error {
	return dara.Validate(s)
}

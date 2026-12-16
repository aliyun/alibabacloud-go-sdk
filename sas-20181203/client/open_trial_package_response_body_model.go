// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iOpenTrialPackageResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *OpenTrialPackageResponseBody
	GetRequestId() *string
}

type OpenTrialPackageResponseBody struct {
	// example:
	//
	// 3B3F3A90-46A5-4023-A2D8-D68B14262F96
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s OpenTrialPackageResponseBody) String() string {
	return dara.Prettify(s)
}

func (s OpenTrialPackageResponseBody) GoString() string {
	return s.String()
}

func (s *OpenTrialPackageResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *OpenTrialPackageResponseBody) SetRequestId(v string) *OpenTrialPackageResponseBody {
	s.RequestId = &v
	return s
}

func (s *OpenTrialPackageResponseBody) Validate() error {
	return dara.Validate(s)
}

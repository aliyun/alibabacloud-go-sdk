// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifySearchServerlessConfResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *ModifySearchServerlessConfResponseBody
	GetRequestId() *string
}

type ModifySearchServerlessConfResponseBody struct {
	// The unique identifier of the current request, which is used to locate the request. This is not a background task ID.
	//
	// example:
	//
	// 5E71541A-6007-4DCC-A38A-F872C31FEB45
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s ModifySearchServerlessConfResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ModifySearchServerlessConfResponseBody) GoString() string {
	return s.String()
}

func (s *ModifySearchServerlessConfResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ModifySearchServerlessConfResponseBody) SetRequestId(v string) *ModifySearchServerlessConfResponseBody {
	s.RequestId = &v
	return s
}

func (s *ModifySearchServerlessConfResponseBody) Validate() error {
	return dara.Validate(s)
}

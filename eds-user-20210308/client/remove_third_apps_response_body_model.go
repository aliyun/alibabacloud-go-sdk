// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRemoveThirdAppsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *RemoveThirdAppsResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *RemoveThirdAppsResponseBody
	GetSuccess() *bool
}

type RemoveThirdAppsResponseBody struct {
	// The unique ID of the request.
	//
	// example:
	//
	// 1CBAFFAB-B697-4049-A9B1-67E1FC5F****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the third-party application is successfully deleted.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s RemoveThirdAppsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s RemoveThirdAppsResponseBody) GoString() string {
	return s.String()
}

func (s *RemoveThirdAppsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *RemoveThirdAppsResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *RemoveThirdAppsResponseBody) SetRequestId(v string) *RemoveThirdAppsResponseBody {
	s.RequestId = &v
	return s
}

func (s *RemoveThirdAppsResponseBody) SetSuccess(v bool) *RemoveThirdAppsResponseBody {
	s.Success = &v
	return s
}

func (s *RemoveThirdAppsResponseBody) Validate() error {
	return dara.Validate(s)
}

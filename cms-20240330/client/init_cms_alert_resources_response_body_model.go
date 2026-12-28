// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iInitCmsAlertResourcesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *InitCmsAlertResourcesResponseBody
	GetCode() *string
	SetMessage(v string) *InitCmsAlertResourcesResponseBody
	GetMessage() *string
	SetRequestId(v string) *InitCmsAlertResourcesResponseBody
	GetRequestId() *string
}

type InitCmsAlertResourcesResponseBody struct {
	// The business status code. The string `200` is returned when the alert resources are successfully initialized.
	//
	// example:
	//
	// 200
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The error message returned when initialization fails. This field is omitted when initialization succeeds. An example of this field is the `InvalidWorkspaceName` error (HTTP 400) prompt returned when the workspace name contains invalid characters. A `code` value of `200` indicates successful initialization.
	//
	// example:
	//
	// The workspace name contains invalid characters.
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// Id of the request
	//
	// example:
	//
	// 7D36CBD2-8BE4-4C41-9B28-1A52BF7B54E9
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s InitCmsAlertResourcesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s InitCmsAlertResourcesResponseBody) GoString() string {
	return s.String()
}

func (s *InitCmsAlertResourcesResponseBody) GetCode() *string {
	return s.Code
}

func (s *InitCmsAlertResourcesResponseBody) GetMessage() *string {
	return s.Message
}

func (s *InitCmsAlertResourcesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *InitCmsAlertResourcesResponseBody) SetCode(v string) *InitCmsAlertResourcesResponseBody {
	s.Code = &v
	return s
}

func (s *InitCmsAlertResourcesResponseBody) SetMessage(v string) *InitCmsAlertResourcesResponseBody {
	s.Message = &v
	return s
}

func (s *InitCmsAlertResourcesResponseBody) SetRequestId(v string) *InitCmsAlertResourcesResponseBody {
	s.RequestId = &v
	return s
}

func (s *InitCmsAlertResourcesResponseBody) Validate() error {
	return dara.Validate(s)
}

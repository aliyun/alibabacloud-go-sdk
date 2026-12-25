// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateNetworkAccessResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *UpdateNetworkAccessResponseBody
	GetCode() *string
	SetData(v *UpdateNetworkAccessResponseBodyData) *UpdateNetworkAccessResponseBody
	GetData() *UpdateNetworkAccessResponseBodyData
	SetMessage(v string) *UpdateNetworkAccessResponseBody
	GetMessage() *string
	SetRequestId(v string) *UpdateNetworkAccessResponseBody
	GetRequestId() *string
}

type UpdateNetworkAccessResponseBody struct {
	// The response status code.
	//
	// example:
	//
	// 200
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The change result of the multi-tenant gateway. A successful request only indicates that the request is accepted or the original operation is returned. Check whether the status in the summary is Succeeded to confirm completion. The original response is retained for common gateways.
	Data *UpdateNetworkAccessResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The response message.
	//
	// example:
	//
	// success
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// Id of the request
	//
	// example:
	//
	// 019F3F7D-9EC4-5F8B-A3F7-97E1369C31BD
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s UpdateNetworkAccessResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateNetworkAccessResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateNetworkAccessResponseBody) GetCode() *string {
	return s.Code
}

func (s *UpdateNetworkAccessResponseBody) GetData() *UpdateNetworkAccessResponseBodyData {
	return s.Data
}

func (s *UpdateNetworkAccessResponseBody) GetMessage() *string {
	return s.Message
}

func (s *UpdateNetworkAccessResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpdateNetworkAccessResponseBody) SetCode(v string) *UpdateNetworkAccessResponseBody {
	s.Code = &v
	return s
}

func (s *UpdateNetworkAccessResponseBody) SetData(v *UpdateNetworkAccessResponseBodyData) *UpdateNetworkAccessResponseBody {
	s.Data = v
	return s
}

func (s *UpdateNetworkAccessResponseBody) SetMessage(v string) *UpdateNetworkAccessResponseBody {
	s.Message = &v
	return s
}

func (s *UpdateNetworkAccessResponseBody) SetRequestId(v string) *UpdateNetworkAccessResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpdateNetworkAccessResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateNetworkAccessResponseBodyData struct {
	NetworkAccessOperation *GatewayNetworkAccessOperation `json:"networkAccessOperation,omitempty" xml:"networkAccessOperation,omitempty"`
}

func (s UpdateNetworkAccessResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s UpdateNetworkAccessResponseBodyData) GoString() string {
	return s.String()
}

func (s *UpdateNetworkAccessResponseBodyData) GetNetworkAccessOperation() *GatewayNetworkAccessOperation {
	return s.NetworkAccessOperation
}

func (s *UpdateNetworkAccessResponseBodyData) SetNetworkAccessOperation(v *GatewayNetworkAccessOperation) *UpdateNetworkAccessResponseBodyData {
	s.NetworkAccessOperation = v
	return s
}

func (s *UpdateNetworkAccessResponseBodyData) Validate() error {
	if s.NetworkAccessOperation != nil {
		if err := s.NetworkAccessOperation.Validate(); err != nil {
			return err
		}
	}
	return nil
}

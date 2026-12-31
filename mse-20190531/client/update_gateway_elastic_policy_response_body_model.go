// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateGatewayElasticPolicyResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v int32) *UpdateGatewayElasticPolicyResponseBody
	GetCode() *int32
	SetData(v *UpdateGatewayElasticPolicyResponseBodyData) *UpdateGatewayElasticPolicyResponseBody
	GetData() *UpdateGatewayElasticPolicyResponseBodyData
	SetHttpStatusCode(v int32) *UpdateGatewayElasticPolicyResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *UpdateGatewayElasticPolicyResponseBody
	GetMessage() *string
	SetRequestId(v string) *UpdateGatewayElasticPolicyResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *UpdateGatewayElasticPolicyResponseBody
	GetSuccess() *bool
}

type UpdateGatewayElasticPolicyResponseBody struct {
	// The business status code. A value of 200 indicates that the request is successful.
	//
	// example:
	//
	// 200
	Code *int32 `json:"Code,omitempty" xml:"Code,omitempty"`
	// The update result of the elastic policy, which includes the unique ID of the target gateway.
	Data *UpdateGatewayElasticPolicyResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The HTTP status code.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"HttpStatusCode,omitempty" xml:"HttpStatusCode,omitempty"`
	// The description of the request processing result. If the request fails, the cause of the failure is returned.
	//
	// example:
	//
	// The request is processed successfully
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The unique ID of the request. You can provide this ID for troubleshooting.
	//
	// example:
	//
	// A1B2C3D4-5678-4ABC-9DEF-0123456789AB
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful. A value of true indicates success, and a value of false indicates failure.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s UpdateGatewayElasticPolicyResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateGatewayElasticPolicyResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateGatewayElasticPolicyResponseBody) GetCode() *int32 {
	return s.Code
}

func (s *UpdateGatewayElasticPolicyResponseBody) GetData() *UpdateGatewayElasticPolicyResponseBodyData {
	return s.Data
}

func (s *UpdateGatewayElasticPolicyResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *UpdateGatewayElasticPolicyResponseBody) GetMessage() *string {
	return s.Message
}

func (s *UpdateGatewayElasticPolicyResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpdateGatewayElasticPolicyResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *UpdateGatewayElasticPolicyResponseBody) SetCode(v int32) *UpdateGatewayElasticPolicyResponseBody {
	s.Code = &v
	return s
}

func (s *UpdateGatewayElasticPolicyResponseBody) SetData(v *UpdateGatewayElasticPolicyResponseBodyData) *UpdateGatewayElasticPolicyResponseBody {
	s.Data = v
	return s
}

func (s *UpdateGatewayElasticPolicyResponseBody) SetHttpStatusCode(v int32) *UpdateGatewayElasticPolicyResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *UpdateGatewayElasticPolicyResponseBody) SetMessage(v string) *UpdateGatewayElasticPolicyResponseBody {
	s.Message = &v
	return s
}

func (s *UpdateGatewayElasticPolicyResponseBody) SetRequestId(v string) *UpdateGatewayElasticPolicyResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpdateGatewayElasticPolicyResponseBody) SetSuccess(v bool) *UpdateGatewayElasticPolicyResponseBody {
	s.Success = &v
	return s
}

func (s *UpdateGatewayElasticPolicyResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateGatewayElasticPolicyResponseBodyData struct {
	// The unique ID of the gateway updated in this request.
	//
	// example:
	//
	// gw-1a2b3c4d5e6f****
	GatewayUniqueId *string `json:"GatewayUniqueId,omitempty" xml:"GatewayUniqueId,omitempty"`
}

func (s UpdateGatewayElasticPolicyResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s UpdateGatewayElasticPolicyResponseBodyData) GoString() string {
	return s.String()
}

func (s *UpdateGatewayElasticPolicyResponseBodyData) GetGatewayUniqueId() *string {
	return s.GatewayUniqueId
}

func (s *UpdateGatewayElasticPolicyResponseBodyData) SetGatewayUniqueId(v string) *UpdateGatewayElasticPolicyResponseBodyData {
	s.GatewayUniqueId = &v
	return s
}

func (s *UpdateGatewayElasticPolicyResponseBodyData) Validate() error {
	return dara.Validate(s)
}

// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateMcpResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *UpdateMcpResponseBody
	GetCode() *string
	SetData(v *UpdateMcpResponseBodyData) *UpdateMcpResponseBody
	GetData() *UpdateMcpResponseBodyData
	SetHttpStatusCode(v int32) *UpdateMcpResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *UpdateMcpResponseBody
	GetMessage() *string
	SetRequestId(v string) *UpdateMcpResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *UpdateMcpResponseBody
	GetSuccess() *bool
}

type UpdateMcpResponseBody struct {
	// The business status code.
	//
	// example:
	//
	// Success
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// For the VIRTUAL type, the update status, revision number, and publish task ID are returned. For a standard MCP, the original empty data response is retained.
	Data *UpdateMcpResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The HTTP status code.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"httpStatusCode,omitempty" xml:"httpStatusCode,omitempty"`
	// The response message.
	//
	// example:
	//
	// Request processed successfully
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// The request ID.
	//
	// example:
	//
	// A1B2C3D4-E5F6-47A8-90AB-CDEF12345678
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// Indicates whether the request is successful.
	Success *bool `json:"success,omitempty" xml:"success,omitempty"`
}

func (s UpdateMcpResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateMcpResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateMcpResponseBody) GetCode() *string {
	return s.Code
}

func (s *UpdateMcpResponseBody) GetData() *UpdateMcpResponseBodyData {
	return s.Data
}

func (s *UpdateMcpResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *UpdateMcpResponseBody) GetMessage() *string {
	return s.Message
}

func (s *UpdateMcpResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpdateMcpResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *UpdateMcpResponseBody) SetCode(v string) *UpdateMcpResponseBody {
	s.Code = &v
	return s
}

func (s *UpdateMcpResponseBody) SetData(v *UpdateMcpResponseBodyData) *UpdateMcpResponseBody {
	s.Data = v
	return s
}

func (s *UpdateMcpResponseBody) SetHttpStatusCode(v int32) *UpdateMcpResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *UpdateMcpResponseBody) SetMessage(v string) *UpdateMcpResponseBody {
	s.Message = &v
	return s
}

func (s *UpdateMcpResponseBody) SetRequestId(v string) *UpdateMcpResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpdateMcpResponseBody) SetSuccess(v bool) *UpdateMcpResponseBody {
	s.Success = &v
	return s
}

func (s *UpdateMcpResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateMcpResponseBodyData struct {
	// The currently applied revision number of the virtual MCP.
	//
	// example:
	//
	// 1
	AppliedRevision *int64 `json:"appliedRevision,omitempty" xml:"appliedRevision,omitempty"`
	// The ID of the MCP service updated in this request.
	//
	// example:
	//
	// mcp-server-virtual-1
	McpServerId *string `json:"mcpServerId,omitempty" xml:"mcpServerId,omitempty"`
	// The ID of the most recent publish task for the virtual MCP.
	//
	// example:
	//
	// task-1234567890
	OperationTaskId *string `json:"operationTaskId,omitempty" xml:"operationTaskId,omitempty"`
	// The target revision number of the virtual MCP.
	//
	// example:
	//
	// 2
	Revision *int64 `json:"revision,omitempty" xml:"revision,omitempty"`
	// The resource status after the update is accepted. The UPDATING status does not indicate that the update has taken effect.
	//
	// example:
	//
	// UPDATING
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
}

func (s UpdateMcpResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s UpdateMcpResponseBodyData) GoString() string {
	return s.String()
}

func (s *UpdateMcpResponseBodyData) GetAppliedRevision() *int64 {
	return s.AppliedRevision
}

func (s *UpdateMcpResponseBodyData) GetMcpServerId() *string {
	return s.McpServerId
}

func (s *UpdateMcpResponseBodyData) GetOperationTaskId() *string {
	return s.OperationTaskId
}

func (s *UpdateMcpResponseBodyData) GetRevision() *int64 {
	return s.Revision
}

func (s *UpdateMcpResponseBodyData) GetStatus() *string {
	return s.Status
}

func (s *UpdateMcpResponseBodyData) SetAppliedRevision(v int64) *UpdateMcpResponseBodyData {
	s.AppliedRevision = &v
	return s
}

func (s *UpdateMcpResponseBodyData) SetMcpServerId(v string) *UpdateMcpResponseBodyData {
	s.McpServerId = &v
	return s
}

func (s *UpdateMcpResponseBodyData) SetOperationTaskId(v string) *UpdateMcpResponseBodyData {
	s.OperationTaskId = &v
	return s
}

func (s *UpdateMcpResponseBodyData) SetRevision(v int64) *UpdateMcpResponseBodyData {
	s.Revision = &v
	return s
}

func (s *UpdateMcpResponseBodyData) SetStatus(v string) *UpdateMcpResponseBodyData {
	s.Status = &v
	return s
}

func (s *UpdateMcpResponseBodyData) Validate() error {
	return dara.Validate(s)
}

// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iBatchValidateVirtualMcpToolsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *BatchValidateVirtualMcpToolsResponseBody
	GetCode() *string
	SetData(v *BatchValidateVirtualMcpToolsResponseBodyData) *BatchValidateVirtualMcpToolsResponseBody
	GetData() *BatchValidateVirtualMcpToolsResponseBodyData
	SetHttpStatusCode(v int32) *BatchValidateVirtualMcpToolsResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *BatchValidateVirtualMcpToolsResponseBody
	GetMessage() *string
	SetRequestId(v string) *BatchValidateVirtualMcpToolsResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *BatchValidateVirtualMcpToolsResponseBody
	GetSuccess() *bool
}

type BatchValidateVirtualMcpToolsResponseBody struct {
	// The business status code.
	//
	// example:
	//
	// SUCCESS
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The validation result.
	Data *BatchValidateVirtualMcpToolsResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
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
	// success
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// The request ID.
	//
	// example:
	//
	// request-123456
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// Indicates whether the request is successful.
	//
	// example:
	//
	// true
	Success *bool `json:"success,omitempty" xml:"success,omitempty"`
}

func (s BatchValidateVirtualMcpToolsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s BatchValidateVirtualMcpToolsResponseBody) GoString() string {
	return s.String()
}

func (s *BatchValidateVirtualMcpToolsResponseBody) GetCode() *string {
	return s.Code
}

func (s *BatchValidateVirtualMcpToolsResponseBody) GetData() *BatchValidateVirtualMcpToolsResponseBodyData {
	return s.Data
}

func (s *BatchValidateVirtualMcpToolsResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *BatchValidateVirtualMcpToolsResponseBody) GetMessage() *string {
	return s.Message
}

func (s *BatchValidateVirtualMcpToolsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *BatchValidateVirtualMcpToolsResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *BatchValidateVirtualMcpToolsResponseBody) SetCode(v string) *BatchValidateVirtualMcpToolsResponseBody {
	s.Code = &v
	return s
}

func (s *BatchValidateVirtualMcpToolsResponseBody) SetData(v *BatchValidateVirtualMcpToolsResponseBodyData) *BatchValidateVirtualMcpToolsResponseBody {
	s.Data = v
	return s
}

func (s *BatchValidateVirtualMcpToolsResponseBody) SetHttpStatusCode(v int32) *BatchValidateVirtualMcpToolsResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *BatchValidateVirtualMcpToolsResponseBody) SetMessage(v string) *BatchValidateVirtualMcpToolsResponseBody {
	s.Message = &v
	return s
}

func (s *BatchValidateVirtualMcpToolsResponseBody) SetRequestId(v string) *BatchValidateVirtualMcpToolsResponseBody {
	s.RequestId = &v
	return s
}

func (s *BatchValidateVirtualMcpToolsResponseBody) SetSuccess(v bool) *BatchValidateVirtualMcpToolsResponseBody {
	s.Success = &v
	return s
}

func (s *BatchValidateVirtualMcpToolsResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type BatchValidateVirtualMcpToolsResponseBodyData struct {
	// The validation submission time in UTC ISO 8601 format.
	//
	// example:
	//
	// 2026-11-25T10:00:00Z
	CreatedAt *string `json:"createdAt,omitempty" xml:"createdAt,omitempty"`
	// Returned only when the status is FAILED. Workspace.NotFound indicates that the workspace no longer exists during execution. ValidationFailed indicates a task execution exception. Source MCP read failures are returned through items.sources.reasonCode, and the corresponding task status is PARTIAL_FAILED.
	//
	// example:
	//
	// ValidationFailed
	FailureCode *string `json:"failureCode,omitempty" xml:"failureCode,omitempty"`
	// The secure reason description returned only when the status is FAILED. It does not contain internal exceptions, credentials, or upstream raw responses. When querying a failed task, the API itself still returns a success response. You need to read data.status and this field.
	//
	// example:
	//
	// Failed to validate virtual MCP tools.
	FailureMessage *string `json:"failureMessage,omitempty" xml:"failureMessage,omitempty"`
	// The validation completion time in UTC ISO 8601 format.
	//
	// example:
	//
	// 2026-11-25T10:00:05Z
	FinishedAt *string `json:"finishedAt,omitempty" xml:"finishedAt,omitempty"`
	// The itemized validation report. Tool selections are not modified.
	Items []*BatchValidateVirtualMcpToolsResponseBodyDataItems `json:"items,omitempty" xml:"items,omitempty" type:"Repeated"`
	// The validation status. Valid values: PENDING, RUNNING, COMPLETED, PARTIAL_FAILED, and FAILED.
	//
	// example:
	//
	// COMPLETED
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The validation task ID.
	//
	// example:
	//
	// val-1234567890
	ValidationId *string `json:"validationId,omitempty" xml:"validationId,omitempty"`
}

func (s BatchValidateVirtualMcpToolsResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s BatchValidateVirtualMcpToolsResponseBodyData) GoString() string {
	return s.String()
}

func (s *BatchValidateVirtualMcpToolsResponseBodyData) GetCreatedAt() *string {
	return s.CreatedAt
}

func (s *BatchValidateVirtualMcpToolsResponseBodyData) GetFailureCode() *string {
	return s.FailureCode
}

func (s *BatchValidateVirtualMcpToolsResponseBodyData) GetFailureMessage() *string {
	return s.FailureMessage
}

func (s *BatchValidateVirtualMcpToolsResponseBodyData) GetFinishedAt() *string {
	return s.FinishedAt
}

func (s *BatchValidateVirtualMcpToolsResponseBodyData) GetItems() []*BatchValidateVirtualMcpToolsResponseBodyDataItems {
	return s.Items
}

func (s *BatchValidateVirtualMcpToolsResponseBodyData) GetStatus() *string {
	return s.Status
}

func (s *BatchValidateVirtualMcpToolsResponseBodyData) GetValidationId() *string {
	return s.ValidationId
}

func (s *BatchValidateVirtualMcpToolsResponseBodyData) SetCreatedAt(v string) *BatchValidateVirtualMcpToolsResponseBodyData {
	s.CreatedAt = &v
	return s
}

func (s *BatchValidateVirtualMcpToolsResponseBodyData) SetFailureCode(v string) *BatchValidateVirtualMcpToolsResponseBodyData {
	s.FailureCode = &v
	return s
}

func (s *BatchValidateVirtualMcpToolsResponseBodyData) SetFailureMessage(v string) *BatchValidateVirtualMcpToolsResponseBodyData {
	s.FailureMessage = &v
	return s
}

func (s *BatchValidateVirtualMcpToolsResponseBodyData) SetFinishedAt(v string) *BatchValidateVirtualMcpToolsResponseBodyData {
	s.FinishedAt = &v
	return s
}

func (s *BatchValidateVirtualMcpToolsResponseBodyData) SetItems(v []*BatchValidateVirtualMcpToolsResponseBodyDataItems) *BatchValidateVirtualMcpToolsResponseBodyData {
	s.Items = v
	return s
}

func (s *BatchValidateVirtualMcpToolsResponseBodyData) SetStatus(v string) *BatchValidateVirtualMcpToolsResponseBodyData {
	s.Status = &v
	return s
}

func (s *BatchValidateVirtualMcpToolsResponseBodyData) SetValidationId(v string) *BatchValidateVirtualMcpToolsResponseBodyData {
	s.ValidationId = &v
	return s
}

func (s *BatchValidateVirtualMcpToolsResponseBodyData) Validate() error {
	if s.Items != nil {
		for _, item := range s.Items {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type BatchValidateVirtualMcpToolsResponseBodyDataItems struct {
	// The revision number checked in this validation.
	//
	// example:
	//
	// 3
	CheckedRevision *int64 `json:"checkedRevision,omitempty" xml:"checkedRevision,omitempty"`
	// The results returned by source.
	Sources []*BatchValidateVirtualMcpToolsResponseBodyDataItemsSources `json:"sources,omitempty" xml:"sources,omitempty" type:"Repeated"`
	// The checked virtual MCP ID.
	//
	// example:
	//
	// mcp-server-virtual-1
	VirtualMcpServerId *string `json:"virtualMcpServerId,omitempty" xml:"virtualMcpServerId,omitempty"`
}

func (s BatchValidateVirtualMcpToolsResponseBodyDataItems) String() string {
	return dara.Prettify(s)
}

func (s BatchValidateVirtualMcpToolsResponseBodyDataItems) GoString() string {
	return s.String()
}

func (s *BatchValidateVirtualMcpToolsResponseBodyDataItems) GetCheckedRevision() *int64 {
	return s.CheckedRevision
}

func (s *BatchValidateVirtualMcpToolsResponseBodyDataItems) GetSources() []*BatchValidateVirtualMcpToolsResponseBodyDataItemsSources {
	return s.Sources
}

func (s *BatchValidateVirtualMcpToolsResponseBodyDataItems) GetVirtualMcpServerId() *string {
	return s.VirtualMcpServerId
}

func (s *BatchValidateVirtualMcpToolsResponseBodyDataItems) SetCheckedRevision(v int64) *BatchValidateVirtualMcpToolsResponseBodyDataItems {
	s.CheckedRevision = &v
	return s
}

func (s *BatchValidateVirtualMcpToolsResponseBodyDataItems) SetSources(v []*BatchValidateVirtualMcpToolsResponseBodyDataItemsSources) *BatchValidateVirtualMcpToolsResponseBodyDataItems {
	s.Sources = v
	return s
}

func (s *BatchValidateVirtualMcpToolsResponseBodyDataItems) SetVirtualMcpServerId(v string) *BatchValidateVirtualMcpToolsResponseBodyDataItems {
	s.VirtualMcpServerId = &v
	return s
}

func (s *BatchValidateVirtualMcpToolsResponseBodyDataItems) Validate() error {
	if s.Sources != nil {
		for _, item := range s.Sources {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type BatchValidateVirtualMcpToolsResponseBodyDataItemsSources struct {
	// The virtual MCP IDs that reference this source. This field is for display purposes only.
	AffectedVirtualMcps []*string `json:"affectedVirtualMcps,omitempty" xml:"affectedVirtualMcps,omitempty" type:"Repeated"`
	// The source check time in UTC ISO 8601 format.
	//
	// example:
	//
	// 2026-11-25T10:00:03Z
	CheckedAt *string `json:"checkedAt,omitempty" xml:"checkedAt,omitempty"`
	// The source MCP ID.
	//
	// example:
	//
	// mcp-server-source-1
	McpServerId *string `json:"mcpServerId,omitempty" xml:"mcpServerId,omitempty"`
	// The reason code for an unreadable source. A read failure is not treated as a tool deletion.
	//
	// example:
	//
	// SourceUnavailable
	ReasonCode *string `json:"reasonCode,omitempty" xml:"reasonCode,omitempty"`
	// The source read status. Valid values: AVAILABLE and UNKNOWN.
	//
	// example:
	//
	// AVAILABLE
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The validation results of the selected tools.
	Tools []*BatchValidateVirtualMcpToolsResponseBodyDataItemsSourcesTools `json:"tools,omitempty" xml:"tools,omitempty" type:"Repeated"`
}

func (s BatchValidateVirtualMcpToolsResponseBodyDataItemsSources) String() string {
	return dara.Prettify(s)
}

func (s BatchValidateVirtualMcpToolsResponseBodyDataItemsSources) GoString() string {
	return s.String()
}

func (s *BatchValidateVirtualMcpToolsResponseBodyDataItemsSources) GetAffectedVirtualMcps() []*string {
	return s.AffectedVirtualMcps
}

func (s *BatchValidateVirtualMcpToolsResponseBodyDataItemsSources) GetCheckedAt() *string {
	return s.CheckedAt
}

func (s *BatchValidateVirtualMcpToolsResponseBodyDataItemsSources) GetMcpServerId() *string {
	return s.McpServerId
}

func (s *BatchValidateVirtualMcpToolsResponseBodyDataItemsSources) GetReasonCode() *string {
	return s.ReasonCode
}

func (s *BatchValidateVirtualMcpToolsResponseBodyDataItemsSources) GetStatus() *string {
	return s.Status
}

func (s *BatchValidateVirtualMcpToolsResponseBodyDataItemsSources) GetTools() []*BatchValidateVirtualMcpToolsResponseBodyDataItemsSourcesTools {
	return s.Tools
}

func (s *BatchValidateVirtualMcpToolsResponseBodyDataItemsSources) SetAffectedVirtualMcps(v []*string) *BatchValidateVirtualMcpToolsResponseBodyDataItemsSources {
	s.AffectedVirtualMcps = v
	return s
}

func (s *BatchValidateVirtualMcpToolsResponseBodyDataItemsSources) SetCheckedAt(v string) *BatchValidateVirtualMcpToolsResponseBodyDataItemsSources {
	s.CheckedAt = &v
	return s
}

func (s *BatchValidateVirtualMcpToolsResponseBodyDataItemsSources) SetMcpServerId(v string) *BatchValidateVirtualMcpToolsResponseBodyDataItemsSources {
	s.McpServerId = &v
	return s
}

func (s *BatchValidateVirtualMcpToolsResponseBodyDataItemsSources) SetReasonCode(v string) *BatchValidateVirtualMcpToolsResponseBodyDataItemsSources {
	s.ReasonCode = &v
	return s
}

func (s *BatchValidateVirtualMcpToolsResponseBodyDataItemsSources) SetStatus(v string) *BatchValidateVirtualMcpToolsResponseBodyDataItemsSources {
	s.Status = &v
	return s
}

func (s *BatchValidateVirtualMcpToolsResponseBodyDataItemsSources) SetTools(v []*BatchValidateVirtualMcpToolsResponseBodyDataItemsSourcesTools) *BatchValidateVirtualMcpToolsResponseBodyDataItemsSources {
	s.Tools = v
	return s
}

func (s *BatchValidateVirtualMcpToolsResponseBodyDataItemsSources) Validate() error {
	if s.Tools != nil {
		for _, item := range s.Tools {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type BatchValidateVirtualMcpToolsResponseBodyDataItemsSourcesTools struct {
	// The current definition. This field is not returned if the read operation fails or the tool does not exist.
	CurrentDefinition *BatchValidateVirtualMcpToolsResponseBodyDataItemsSourcesToolsCurrentDefinition `json:"currentDefinition,omitempty" xml:"currentDefinition,omitempty" type:"Struct"`
	// The digest of the current definition.
	//
	// example:
	//
	// e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855
	CurrentDigest *string `json:"currentDigest,omitempty" xml:"currentDigest,omitempty"`
	// The source tool name.
	//
	// example:
	//
	// get-current-time
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The digest saved at the time of selection.
	//
	// example:
	//
	// e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855
	SavedDigest *string `json:"savedDigest,omitempty" xml:"savedDigest,omitempty"`
	// The tool status. Valid values: UNCHANGED, CHANGED, REMOVED, and UNKNOWN.
	//
	// example:
	//
	// UNCHANGED
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
}

func (s BatchValidateVirtualMcpToolsResponseBodyDataItemsSourcesTools) String() string {
	return dara.Prettify(s)
}

func (s BatchValidateVirtualMcpToolsResponseBodyDataItemsSourcesTools) GoString() string {
	return s.String()
}

func (s *BatchValidateVirtualMcpToolsResponseBodyDataItemsSourcesTools) GetCurrentDefinition() *BatchValidateVirtualMcpToolsResponseBodyDataItemsSourcesToolsCurrentDefinition {
	return s.CurrentDefinition
}

func (s *BatchValidateVirtualMcpToolsResponseBodyDataItemsSourcesTools) GetCurrentDigest() *string {
	return s.CurrentDigest
}

func (s *BatchValidateVirtualMcpToolsResponseBodyDataItemsSourcesTools) GetName() *string {
	return s.Name
}

func (s *BatchValidateVirtualMcpToolsResponseBodyDataItemsSourcesTools) GetSavedDigest() *string {
	return s.SavedDigest
}

func (s *BatchValidateVirtualMcpToolsResponseBodyDataItemsSourcesTools) GetStatus() *string {
	return s.Status
}

func (s *BatchValidateVirtualMcpToolsResponseBodyDataItemsSourcesTools) SetCurrentDefinition(v *BatchValidateVirtualMcpToolsResponseBodyDataItemsSourcesToolsCurrentDefinition) *BatchValidateVirtualMcpToolsResponseBodyDataItemsSourcesTools {
	s.CurrentDefinition = v
	return s
}

func (s *BatchValidateVirtualMcpToolsResponseBodyDataItemsSourcesTools) SetCurrentDigest(v string) *BatchValidateVirtualMcpToolsResponseBodyDataItemsSourcesTools {
	s.CurrentDigest = &v
	return s
}

func (s *BatchValidateVirtualMcpToolsResponseBodyDataItemsSourcesTools) SetName(v string) *BatchValidateVirtualMcpToolsResponseBodyDataItemsSourcesTools {
	s.Name = &v
	return s
}

func (s *BatchValidateVirtualMcpToolsResponseBodyDataItemsSourcesTools) SetSavedDigest(v string) *BatchValidateVirtualMcpToolsResponseBodyDataItemsSourcesTools {
	s.SavedDigest = &v
	return s
}

func (s *BatchValidateVirtualMcpToolsResponseBodyDataItemsSourcesTools) SetStatus(v string) *BatchValidateVirtualMcpToolsResponseBodyDataItemsSourcesTools {
	s.Status = &v
	return s
}

func (s *BatchValidateVirtualMcpToolsResponseBodyDataItemsSourcesTools) Validate() error {
	if s.CurrentDefinition != nil {
		if err := s.CurrentDefinition.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type BatchValidateVirtualMcpToolsResponseBodyDataItemsSourcesToolsCurrentDefinition struct {
	// The JSON schema for input parameters.
	//
	// example:
	//
	// {"type":"object","properties":{}}
	InputSchema *string `json:"inputSchema,omitempty" xml:"inputSchema,omitempty"`
	// The JSON schema for output results.
	//
	// example:
	//
	// {"type":"object","properties":{"time":{"type":"string"}}}
	OutputSchema *string `json:"outputSchema,omitempty" xml:"outputSchema,omitempty"`
	// The tool description.
	//
	// example:
	//
	// Get the current time
	ToolDescription *string `json:"toolDescription,omitempty" xml:"toolDescription,omitempty"`
	// The tool name.
	//
	// example:
	//
	// get-current-time
	ToolName *string `json:"toolName,omitempty" xml:"toolName,omitempty"`
}

func (s BatchValidateVirtualMcpToolsResponseBodyDataItemsSourcesToolsCurrentDefinition) String() string {
	return dara.Prettify(s)
}

func (s BatchValidateVirtualMcpToolsResponseBodyDataItemsSourcesToolsCurrentDefinition) GoString() string {
	return s.String()
}

func (s *BatchValidateVirtualMcpToolsResponseBodyDataItemsSourcesToolsCurrentDefinition) GetInputSchema() *string {
	return s.InputSchema
}

func (s *BatchValidateVirtualMcpToolsResponseBodyDataItemsSourcesToolsCurrentDefinition) GetOutputSchema() *string {
	return s.OutputSchema
}

func (s *BatchValidateVirtualMcpToolsResponseBodyDataItemsSourcesToolsCurrentDefinition) GetToolDescription() *string {
	return s.ToolDescription
}

func (s *BatchValidateVirtualMcpToolsResponseBodyDataItemsSourcesToolsCurrentDefinition) GetToolName() *string {
	return s.ToolName
}

func (s *BatchValidateVirtualMcpToolsResponseBodyDataItemsSourcesToolsCurrentDefinition) SetInputSchema(v string) *BatchValidateVirtualMcpToolsResponseBodyDataItemsSourcesToolsCurrentDefinition {
	s.InputSchema = &v
	return s
}

func (s *BatchValidateVirtualMcpToolsResponseBodyDataItemsSourcesToolsCurrentDefinition) SetOutputSchema(v string) *BatchValidateVirtualMcpToolsResponseBodyDataItemsSourcesToolsCurrentDefinition {
	s.OutputSchema = &v
	return s
}

func (s *BatchValidateVirtualMcpToolsResponseBodyDataItemsSourcesToolsCurrentDefinition) SetToolDescription(v string) *BatchValidateVirtualMcpToolsResponseBodyDataItemsSourcesToolsCurrentDefinition {
	s.ToolDescription = &v
	return s
}

func (s *BatchValidateVirtualMcpToolsResponseBodyDataItemsSourcesToolsCurrentDefinition) SetToolName(v string) *BatchValidateVirtualMcpToolsResponseBodyDataItemsSourcesToolsCurrentDefinition {
	s.ToolName = &v
	return s
}

func (s *BatchValidateVirtualMcpToolsResponseBodyDataItemsSourcesToolsCurrentDefinition) Validate() error {
	return dara.Validate(s)
}

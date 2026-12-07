// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetVirtualMcpToolValidationResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *GetVirtualMcpToolValidationResponseBody
	GetCode() *string
	SetData(v *GetVirtualMcpToolValidationResponseBodyData) *GetVirtualMcpToolValidationResponseBody
	GetData() *GetVirtualMcpToolValidationResponseBodyData
	SetHttpStatusCode(v int32) *GetVirtualMcpToolValidationResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *GetVirtualMcpToolValidationResponseBody
	GetMessage() *string
	SetRequestId(v string) *GetVirtualMcpToolValidationResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *GetVirtualMcpToolValidationResponseBody
	GetSuccess() *bool
}

type GetVirtualMcpToolValidationResponseBody struct {
	// The business status code.
	//
	// example:
	//
	// SUCCESS
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The validation result.
	Data *GetVirtualMcpToolValidationResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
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

func (s GetVirtualMcpToolValidationResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetVirtualMcpToolValidationResponseBody) GoString() string {
	return s.String()
}

func (s *GetVirtualMcpToolValidationResponseBody) GetCode() *string {
	return s.Code
}

func (s *GetVirtualMcpToolValidationResponseBody) GetData() *GetVirtualMcpToolValidationResponseBodyData {
	return s.Data
}

func (s *GetVirtualMcpToolValidationResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *GetVirtualMcpToolValidationResponseBody) GetMessage() *string {
	return s.Message
}

func (s *GetVirtualMcpToolValidationResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetVirtualMcpToolValidationResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *GetVirtualMcpToolValidationResponseBody) SetCode(v string) *GetVirtualMcpToolValidationResponseBody {
	s.Code = &v
	return s
}

func (s *GetVirtualMcpToolValidationResponseBody) SetData(v *GetVirtualMcpToolValidationResponseBodyData) *GetVirtualMcpToolValidationResponseBody {
	s.Data = v
	return s
}

func (s *GetVirtualMcpToolValidationResponseBody) SetHttpStatusCode(v int32) *GetVirtualMcpToolValidationResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *GetVirtualMcpToolValidationResponseBody) SetMessage(v string) *GetVirtualMcpToolValidationResponseBody {
	s.Message = &v
	return s
}

func (s *GetVirtualMcpToolValidationResponseBody) SetRequestId(v string) *GetVirtualMcpToolValidationResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetVirtualMcpToolValidationResponseBody) SetSuccess(v bool) *GetVirtualMcpToolValidationResponseBody {
	s.Success = &v
	return s
}

func (s *GetVirtualMcpToolValidationResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetVirtualMcpToolValidationResponseBodyData struct {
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
	// The secure reason description returned only when the status is FAILED. It does not contain internal exceptions, credentials, or upstream raw responses. When querying a failed task, the API operation itself still succeeds. You need to read data.status and this field.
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
	// The itemized validation report. Tool selection is not modified.
	Items []*GetVirtualMcpToolValidationResponseBodyDataItems `json:"items,omitempty" xml:"items,omitempty" type:"Repeated"`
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

func (s GetVirtualMcpToolValidationResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetVirtualMcpToolValidationResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetVirtualMcpToolValidationResponseBodyData) GetCreatedAt() *string {
	return s.CreatedAt
}

func (s *GetVirtualMcpToolValidationResponseBodyData) GetFailureCode() *string {
	return s.FailureCode
}

func (s *GetVirtualMcpToolValidationResponseBodyData) GetFailureMessage() *string {
	return s.FailureMessage
}

func (s *GetVirtualMcpToolValidationResponseBodyData) GetFinishedAt() *string {
	return s.FinishedAt
}

func (s *GetVirtualMcpToolValidationResponseBodyData) GetItems() []*GetVirtualMcpToolValidationResponseBodyDataItems {
	return s.Items
}

func (s *GetVirtualMcpToolValidationResponseBodyData) GetStatus() *string {
	return s.Status
}

func (s *GetVirtualMcpToolValidationResponseBodyData) GetValidationId() *string {
	return s.ValidationId
}

func (s *GetVirtualMcpToolValidationResponseBodyData) SetCreatedAt(v string) *GetVirtualMcpToolValidationResponseBodyData {
	s.CreatedAt = &v
	return s
}

func (s *GetVirtualMcpToolValidationResponseBodyData) SetFailureCode(v string) *GetVirtualMcpToolValidationResponseBodyData {
	s.FailureCode = &v
	return s
}

func (s *GetVirtualMcpToolValidationResponseBodyData) SetFailureMessage(v string) *GetVirtualMcpToolValidationResponseBodyData {
	s.FailureMessage = &v
	return s
}

func (s *GetVirtualMcpToolValidationResponseBodyData) SetFinishedAt(v string) *GetVirtualMcpToolValidationResponseBodyData {
	s.FinishedAt = &v
	return s
}

func (s *GetVirtualMcpToolValidationResponseBodyData) SetItems(v []*GetVirtualMcpToolValidationResponseBodyDataItems) *GetVirtualMcpToolValidationResponseBodyData {
	s.Items = v
	return s
}

func (s *GetVirtualMcpToolValidationResponseBodyData) SetStatus(v string) *GetVirtualMcpToolValidationResponseBodyData {
	s.Status = &v
	return s
}

func (s *GetVirtualMcpToolValidationResponseBodyData) SetValidationId(v string) *GetVirtualMcpToolValidationResponseBodyData {
	s.ValidationId = &v
	return s
}

func (s *GetVirtualMcpToolValidationResponseBodyData) Validate() error {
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

type GetVirtualMcpToolValidationResponseBodyDataItems struct {
	// The revision number for this check.
	//
	// example:
	//
	// 3
	CheckedRevision *int64 `json:"checkedRevision,omitempty" xml:"checkedRevision,omitempty"`
	// The results returned by source.
	Sources []*GetVirtualMcpToolValidationResponseBodyDataItemsSources `json:"sources,omitempty" xml:"sources,omitempty" type:"Repeated"`
	// The ID of the checked virtual MCP.
	//
	// example:
	//
	// mcp-server-virtual-1
	VirtualMcpServerId *string `json:"virtualMcpServerId,omitempty" xml:"virtualMcpServerId,omitempty"`
}

func (s GetVirtualMcpToolValidationResponseBodyDataItems) String() string {
	return dara.Prettify(s)
}

func (s GetVirtualMcpToolValidationResponseBodyDataItems) GoString() string {
	return s.String()
}

func (s *GetVirtualMcpToolValidationResponseBodyDataItems) GetCheckedRevision() *int64 {
	return s.CheckedRevision
}

func (s *GetVirtualMcpToolValidationResponseBodyDataItems) GetSources() []*GetVirtualMcpToolValidationResponseBodyDataItemsSources {
	return s.Sources
}

func (s *GetVirtualMcpToolValidationResponseBodyDataItems) GetVirtualMcpServerId() *string {
	return s.VirtualMcpServerId
}

func (s *GetVirtualMcpToolValidationResponseBodyDataItems) SetCheckedRevision(v int64) *GetVirtualMcpToolValidationResponseBodyDataItems {
	s.CheckedRevision = &v
	return s
}

func (s *GetVirtualMcpToolValidationResponseBodyDataItems) SetSources(v []*GetVirtualMcpToolValidationResponseBodyDataItemsSources) *GetVirtualMcpToolValidationResponseBodyDataItems {
	s.Sources = v
	return s
}

func (s *GetVirtualMcpToolValidationResponseBodyDataItems) SetVirtualMcpServerId(v string) *GetVirtualMcpToolValidationResponseBodyDataItems {
	s.VirtualMcpServerId = &v
	return s
}

func (s *GetVirtualMcpToolValidationResponseBodyDataItems) Validate() error {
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

type GetVirtualMcpToolValidationResponseBodyDataItemsSources struct {
	// The IDs of the virtual MCPs that reference this source. This field is for display purposes only.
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
	// The reason code for an unreadable source. A read failure is not treated as tool deletion.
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
	Tools []*GetVirtualMcpToolValidationResponseBodyDataItemsSourcesTools `json:"tools,omitempty" xml:"tools,omitempty" type:"Repeated"`
}

func (s GetVirtualMcpToolValidationResponseBodyDataItemsSources) String() string {
	return dara.Prettify(s)
}

func (s GetVirtualMcpToolValidationResponseBodyDataItemsSources) GoString() string {
	return s.String()
}

func (s *GetVirtualMcpToolValidationResponseBodyDataItemsSources) GetAffectedVirtualMcps() []*string {
	return s.AffectedVirtualMcps
}

func (s *GetVirtualMcpToolValidationResponseBodyDataItemsSources) GetCheckedAt() *string {
	return s.CheckedAt
}

func (s *GetVirtualMcpToolValidationResponseBodyDataItemsSources) GetMcpServerId() *string {
	return s.McpServerId
}

func (s *GetVirtualMcpToolValidationResponseBodyDataItemsSources) GetReasonCode() *string {
	return s.ReasonCode
}

func (s *GetVirtualMcpToolValidationResponseBodyDataItemsSources) GetStatus() *string {
	return s.Status
}

func (s *GetVirtualMcpToolValidationResponseBodyDataItemsSources) GetTools() []*GetVirtualMcpToolValidationResponseBodyDataItemsSourcesTools {
	return s.Tools
}

func (s *GetVirtualMcpToolValidationResponseBodyDataItemsSources) SetAffectedVirtualMcps(v []*string) *GetVirtualMcpToolValidationResponseBodyDataItemsSources {
	s.AffectedVirtualMcps = v
	return s
}

func (s *GetVirtualMcpToolValidationResponseBodyDataItemsSources) SetCheckedAt(v string) *GetVirtualMcpToolValidationResponseBodyDataItemsSources {
	s.CheckedAt = &v
	return s
}

func (s *GetVirtualMcpToolValidationResponseBodyDataItemsSources) SetMcpServerId(v string) *GetVirtualMcpToolValidationResponseBodyDataItemsSources {
	s.McpServerId = &v
	return s
}

func (s *GetVirtualMcpToolValidationResponseBodyDataItemsSources) SetReasonCode(v string) *GetVirtualMcpToolValidationResponseBodyDataItemsSources {
	s.ReasonCode = &v
	return s
}

func (s *GetVirtualMcpToolValidationResponseBodyDataItemsSources) SetStatus(v string) *GetVirtualMcpToolValidationResponseBodyDataItemsSources {
	s.Status = &v
	return s
}

func (s *GetVirtualMcpToolValidationResponseBodyDataItemsSources) SetTools(v []*GetVirtualMcpToolValidationResponseBodyDataItemsSourcesTools) *GetVirtualMcpToolValidationResponseBodyDataItemsSources {
	s.Tools = v
	return s
}

func (s *GetVirtualMcpToolValidationResponseBodyDataItemsSources) Validate() error {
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

type GetVirtualMcpToolValidationResponseBodyDataItemsSourcesTools struct {
	// The current definition. This field is not returned if the read fails or the tool does not exist.
	CurrentDefinition *GetVirtualMcpToolValidationResponseBodyDataItemsSourcesToolsCurrentDefinition `json:"currentDefinition,omitempty" xml:"currentDefinition,omitempty" type:"Struct"`
	// The digest of the current definition.
	//
	// example:
	//
	// e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855
	CurrentDigest *string `json:"currentDigest,omitempty" xml:"currentDigest,omitempty"`
	// The name of the source tool.
	//
	// example:
	//
	// get-current-time
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The digest saved upon selection.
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

func (s GetVirtualMcpToolValidationResponseBodyDataItemsSourcesTools) String() string {
	return dara.Prettify(s)
}

func (s GetVirtualMcpToolValidationResponseBodyDataItemsSourcesTools) GoString() string {
	return s.String()
}

func (s *GetVirtualMcpToolValidationResponseBodyDataItemsSourcesTools) GetCurrentDefinition() *GetVirtualMcpToolValidationResponseBodyDataItemsSourcesToolsCurrentDefinition {
	return s.CurrentDefinition
}

func (s *GetVirtualMcpToolValidationResponseBodyDataItemsSourcesTools) GetCurrentDigest() *string {
	return s.CurrentDigest
}

func (s *GetVirtualMcpToolValidationResponseBodyDataItemsSourcesTools) GetName() *string {
	return s.Name
}

func (s *GetVirtualMcpToolValidationResponseBodyDataItemsSourcesTools) GetSavedDigest() *string {
	return s.SavedDigest
}

func (s *GetVirtualMcpToolValidationResponseBodyDataItemsSourcesTools) GetStatus() *string {
	return s.Status
}

func (s *GetVirtualMcpToolValidationResponseBodyDataItemsSourcesTools) SetCurrentDefinition(v *GetVirtualMcpToolValidationResponseBodyDataItemsSourcesToolsCurrentDefinition) *GetVirtualMcpToolValidationResponseBodyDataItemsSourcesTools {
	s.CurrentDefinition = v
	return s
}

func (s *GetVirtualMcpToolValidationResponseBodyDataItemsSourcesTools) SetCurrentDigest(v string) *GetVirtualMcpToolValidationResponseBodyDataItemsSourcesTools {
	s.CurrentDigest = &v
	return s
}

func (s *GetVirtualMcpToolValidationResponseBodyDataItemsSourcesTools) SetName(v string) *GetVirtualMcpToolValidationResponseBodyDataItemsSourcesTools {
	s.Name = &v
	return s
}

func (s *GetVirtualMcpToolValidationResponseBodyDataItemsSourcesTools) SetSavedDigest(v string) *GetVirtualMcpToolValidationResponseBodyDataItemsSourcesTools {
	s.SavedDigest = &v
	return s
}

func (s *GetVirtualMcpToolValidationResponseBodyDataItemsSourcesTools) SetStatus(v string) *GetVirtualMcpToolValidationResponseBodyDataItemsSourcesTools {
	s.Status = &v
	return s
}

func (s *GetVirtualMcpToolValidationResponseBodyDataItemsSourcesTools) Validate() error {
	if s.CurrentDefinition != nil {
		if err := s.CurrentDefinition.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetVirtualMcpToolValidationResponseBodyDataItemsSourcesToolsCurrentDefinition struct {
	// The JSON Schema for input parameters.
	//
	// example:
	//
	// {"type":"object","properties":{}}
	InputSchema *string `json:"inputSchema,omitempty" xml:"inputSchema,omitempty"`
	// The JSON Schema for output results.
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

func (s GetVirtualMcpToolValidationResponseBodyDataItemsSourcesToolsCurrentDefinition) String() string {
	return dara.Prettify(s)
}

func (s GetVirtualMcpToolValidationResponseBodyDataItemsSourcesToolsCurrentDefinition) GoString() string {
	return s.String()
}

func (s *GetVirtualMcpToolValidationResponseBodyDataItemsSourcesToolsCurrentDefinition) GetInputSchema() *string {
	return s.InputSchema
}

func (s *GetVirtualMcpToolValidationResponseBodyDataItemsSourcesToolsCurrentDefinition) GetOutputSchema() *string {
	return s.OutputSchema
}

func (s *GetVirtualMcpToolValidationResponseBodyDataItemsSourcesToolsCurrentDefinition) GetToolDescription() *string {
	return s.ToolDescription
}

func (s *GetVirtualMcpToolValidationResponseBodyDataItemsSourcesToolsCurrentDefinition) GetToolName() *string {
	return s.ToolName
}

func (s *GetVirtualMcpToolValidationResponseBodyDataItemsSourcesToolsCurrentDefinition) SetInputSchema(v string) *GetVirtualMcpToolValidationResponseBodyDataItemsSourcesToolsCurrentDefinition {
	s.InputSchema = &v
	return s
}

func (s *GetVirtualMcpToolValidationResponseBodyDataItemsSourcesToolsCurrentDefinition) SetOutputSchema(v string) *GetVirtualMcpToolValidationResponseBodyDataItemsSourcesToolsCurrentDefinition {
	s.OutputSchema = &v
	return s
}

func (s *GetVirtualMcpToolValidationResponseBodyDataItemsSourcesToolsCurrentDefinition) SetToolDescription(v string) *GetVirtualMcpToolValidationResponseBodyDataItemsSourcesToolsCurrentDefinition {
	s.ToolDescription = &v
	return s
}

func (s *GetVirtualMcpToolValidationResponseBodyDataItemsSourcesToolsCurrentDefinition) SetToolName(v string) *GetVirtualMcpToolValidationResponseBodyDataItemsSourcesToolsCurrentDefinition {
	s.ToolName = &v
	return s
}

func (s *GetVirtualMcpToolValidationResponseBodyDataItemsSourcesToolsCurrentDefinition) Validate() error {
	return dara.Validate(s)
}

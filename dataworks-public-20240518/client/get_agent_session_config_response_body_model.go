// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAgentSessionConfigResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetJsonRpcResponse(v *GetAgentSessionConfigResponseBodyJsonRpcResponse) *GetAgentSessionConfigResponseBody
	GetJsonRpcResponse() *GetAgentSessionConfigResponseBodyJsonRpcResponse
	SetRequestId(v string) *GetAgentSessionConfigResponseBody
	GetRequestId() *string
}

type GetAgentSessionConfigResponseBody struct {
	// The JSON-RPC response.
	JsonRpcResponse *GetAgentSessionConfigResponseBodyJsonRpcResponse `json:"JsonRpcResponse,omitempty" xml:"JsonRpcResponse,omitempty" type:"Struct"`
	// The request ID.
	//
	// example:
	//
	// 01A0B6E0-E005-1465-B5DE-5CD17677426F
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s GetAgentSessionConfigResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetAgentSessionConfigResponseBody) GoString() string {
	return s.String()
}

func (s *GetAgentSessionConfigResponseBody) GetJsonRpcResponse() *GetAgentSessionConfigResponseBodyJsonRpcResponse {
	return s.JsonRpcResponse
}

func (s *GetAgentSessionConfigResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetAgentSessionConfigResponseBody) SetJsonRpcResponse(v *GetAgentSessionConfigResponseBodyJsonRpcResponse) *GetAgentSessionConfigResponseBody {
	s.JsonRpcResponse = v
	return s
}

func (s *GetAgentSessionConfigResponseBody) SetRequestId(v string) *GetAgentSessionConfigResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetAgentSessionConfigResponseBody) Validate() error {
	if s.JsonRpcResponse != nil {
		if err := s.JsonRpcResponse.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetAgentSessionConfigResponseBodyJsonRpcResponse struct {
	// The ID of the caller request.
	//
	// example:
	//
	// session-config-001
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// The JSON-RPC version.
	//
	// example:
	//
	// 2.0
	Jsonrpc *string `json:"Jsonrpc,omitempty" xml:"Jsonrpc,omitempty"`
	// The current session configuration.
	Result *GetAgentSessionConfigResponseBodyJsonRpcResponseResult `json:"Result,omitempty" xml:"Result,omitempty" type:"Struct"`
	// The Unix timestamp in milliseconds.
	//
	// example:
	//
	// 1789549200000
	Timestamp *int64 `json:"Timestamp,omitempty" xml:"Timestamp,omitempty"`
}

func (s GetAgentSessionConfigResponseBodyJsonRpcResponse) String() string {
	return dara.Prettify(s)
}

func (s GetAgentSessionConfigResponseBodyJsonRpcResponse) GoString() string {
	return s.String()
}

func (s *GetAgentSessionConfigResponseBodyJsonRpcResponse) GetId() *string {
	return s.Id
}

func (s *GetAgentSessionConfigResponseBodyJsonRpcResponse) GetJsonrpc() *string {
	return s.Jsonrpc
}

func (s *GetAgentSessionConfigResponseBodyJsonRpcResponse) GetResult() *GetAgentSessionConfigResponseBodyJsonRpcResponseResult {
	return s.Result
}

func (s *GetAgentSessionConfigResponseBodyJsonRpcResponse) GetTimestamp() *int64 {
	return s.Timestamp
}

func (s *GetAgentSessionConfigResponseBodyJsonRpcResponse) SetId(v string) *GetAgentSessionConfigResponseBodyJsonRpcResponse {
	s.Id = &v
	return s
}

func (s *GetAgentSessionConfigResponseBodyJsonRpcResponse) SetJsonrpc(v string) *GetAgentSessionConfigResponseBodyJsonRpcResponse {
	s.Jsonrpc = &v
	return s
}

func (s *GetAgentSessionConfigResponseBodyJsonRpcResponse) SetResult(v *GetAgentSessionConfigResponseBodyJsonRpcResponseResult) *GetAgentSessionConfigResponseBodyJsonRpcResponse {
	s.Result = v
	return s
}

func (s *GetAgentSessionConfigResponseBodyJsonRpcResponse) SetTimestamp(v int64) *GetAgentSessionConfigResponseBodyJsonRpcResponse {
	s.Timestamp = &v
	return s
}

func (s *GetAgentSessionConfigResponseBodyJsonRpcResponse) Validate() error {
	if s.Result != nil {
		if err := s.Result.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetAgentSessionConfigResponseBodyJsonRpcResponseResult struct {
	// The execution modes and reasoning effort levels reported by the current runtime and supported by the API. These options vary by model. If no complete options are available for a category, the corresponding item is omitted. If all items are absent, this field is omitted. Use the latest response to refresh these options each time. To list available models, call `ListAgentModels`.
	ConfigOptions []*GetAgentSessionConfigResponseBodyJsonRpcResponseResultConfigOptions `json:"ConfigOptions,omitempty" xml:"ConfigOptions,omitempty" type:"Repeated"`
	// Omitted if the runtime does not provide this value.
	//
	// example:
	//
	// plan
	Mode *string `json:"Mode,omitempty" xml:"Mode,omitempty"`
	// Corresponds to the ModelId returned by ListAgentModels. When specifying a model in InitialConfigOptions, set the Model field to this value.
	//
	// example:
	//
	// qwen3.8-max
	ModelId *string `json:"ModelId,omitempty" xml:"ModelId,omitempty"`
	// Omitted if the runtime does not provide this value.
	//
	// example:
	//
	// medium
	ReasoningEffort *string `json:"ReasoningEffort,omitempty" xml:"ReasoningEffort,omitempty"`
}

func (s GetAgentSessionConfigResponseBodyJsonRpcResponseResult) String() string {
	return dara.Prettify(s)
}

func (s GetAgentSessionConfigResponseBodyJsonRpcResponseResult) GoString() string {
	return s.String()
}

func (s *GetAgentSessionConfigResponseBodyJsonRpcResponseResult) GetConfigOptions() []*GetAgentSessionConfigResponseBodyJsonRpcResponseResultConfigOptions {
	return s.ConfigOptions
}

func (s *GetAgentSessionConfigResponseBodyJsonRpcResponseResult) GetMode() *string {
	return s.Mode
}

func (s *GetAgentSessionConfigResponseBodyJsonRpcResponseResult) GetModelId() *string {
	return s.ModelId
}

func (s *GetAgentSessionConfigResponseBodyJsonRpcResponseResult) GetReasoningEffort() *string {
	return s.ReasoningEffort
}

func (s *GetAgentSessionConfigResponseBodyJsonRpcResponseResult) SetConfigOptions(v []*GetAgentSessionConfigResponseBodyJsonRpcResponseResultConfigOptions) *GetAgentSessionConfigResponseBodyJsonRpcResponseResult {
	s.ConfigOptions = v
	return s
}

func (s *GetAgentSessionConfigResponseBodyJsonRpcResponseResult) SetMode(v string) *GetAgentSessionConfigResponseBodyJsonRpcResponseResult {
	s.Mode = &v
	return s
}

func (s *GetAgentSessionConfigResponseBodyJsonRpcResponseResult) SetModelId(v string) *GetAgentSessionConfigResponseBodyJsonRpcResponseResult {
	s.ModelId = &v
	return s
}

func (s *GetAgentSessionConfigResponseBodyJsonRpcResponseResult) SetReasoningEffort(v string) *GetAgentSessionConfigResponseBodyJsonRpcResponseResult {
	s.ReasoningEffort = &v
	return s
}

func (s *GetAgentSessionConfigResponseBodyJsonRpcResponseResult) Validate() error {
	if s.ConfigOptions != nil {
		for _, item := range s.ConfigOptions {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetAgentSessionConfigResponseBodyJsonRpcResponseResultConfigOptions struct {
	// The value `mode` indicates execution mode, and `thought_level` indicates reasoning effort. This field is used only to group options for display.
	//
	// example:
	//
	// mode
	Category *string `json:"Category,omitempty" xml:"Category,omitempty"`
	// Matches the corresponding active setting in the same response.
	//
	// example:
	//
	// plan
	CurrentValue *string `json:"CurrentValue,omitempty" xml:"CurrentValue,omitempty"`
	// mode corresponds to Mode, and reasoningEffort corresponds to ReasoningEffort. Unrecognized IDs are ignored.
	//
	// example:
	//
	// mode
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// Options are returned in runtime order. The server validates the value when you apply a setting.
	Options []*GetAgentSessionConfigResponseBodyJsonRpcResponseResultConfigOptionsOptions `json:"Options,omitempty" xml:"Options,omitempty" type:"Repeated"`
	// select indicates a single selection from candidate values.
	//
	// example:
	//
	// select
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s GetAgentSessionConfigResponseBodyJsonRpcResponseResultConfigOptions) String() string {
	return dara.Prettify(s)
}

func (s GetAgentSessionConfigResponseBodyJsonRpcResponseResultConfigOptions) GoString() string {
	return s.String()
}

func (s *GetAgentSessionConfigResponseBodyJsonRpcResponseResultConfigOptions) GetCategory() *string {
	return s.Category
}

func (s *GetAgentSessionConfigResponseBodyJsonRpcResponseResultConfigOptions) GetCurrentValue() *string {
	return s.CurrentValue
}

func (s *GetAgentSessionConfigResponseBodyJsonRpcResponseResultConfigOptions) GetId() *string {
	return s.Id
}

func (s *GetAgentSessionConfigResponseBodyJsonRpcResponseResultConfigOptions) GetOptions() []*GetAgentSessionConfigResponseBodyJsonRpcResponseResultConfigOptionsOptions {
	return s.Options
}

func (s *GetAgentSessionConfigResponseBodyJsonRpcResponseResultConfigOptions) GetType() *string {
	return s.Type
}

func (s *GetAgentSessionConfigResponseBodyJsonRpcResponseResultConfigOptions) SetCategory(v string) *GetAgentSessionConfigResponseBodyJsonRpcResponseResultConfigOptions {
	s.Category = &v
	return s
}

func (s *GetAgentSessionConfigResponseBodyJsonRpcResponseResultConfigOptions) SetCurrentValue(v string) *GetAgentSessionConfigResponseBodyJsonRpcResponseResultConfigOptions {
	s.CurrentValue = &v
	return s
}

func (s *GetAgentSessionConfigResponseBodyJsonRpcResponseResultConfigOptions) SetId(v string) *GetAgentSessionConfigResponseBodyJsonRpcResponseResultConfigOptions {
	s.Id = &v
	return s
}

func (s *GetAgentSessionConfigResponseBodyJsonRpcResponseResultConfigOptions) SetOptions(v []*GetAgentSessionConfigResponseBodyJsonRpcResponseResultConfigOptionsOptions) *GetAgentSessionConfigResponseBodyJsonRpcResponseResultConfigOptions {
	s.Options = v
	return s
}

func (s *GetAgentSessionConfigResponseBodyJsonRpcResponseResultConfigOptions) SetType(v string) *GetAgentSessionConfigResponseBodyJsonRpcResponseResultConfigOptions {
	s.Type = &v
	return s
}

func (s *GetAgentSessionConfigResponseBodyJsonRpcResponseResultConfigOptions) Validate() error {
	if s.Options != nil {
		for _, item := range s.Options {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetAgentSessionConfigResponseBodyJsonRpcResponseResultConfigOptionsOptions struct {
	// Used only for display. The candidate value is used if the runtime does not provide a name.
	//
	// example:
	//
	// Plan
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// Pass this value to the corresponding Mode or ReasoningEffort field during configuration.
	//
	// example:
	//
	// plan
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s GetAgentSessionConfigResponseBodyJsonRpcResponseResultConfigOptionsOptions) String() string {
	return dara.Prettify(s)
}

func (s GetAgentSessionConfigResponseBodyJsonRpcResponseResultConfigOptionsOptions) GoString() string {
	return s.String()
}

func (s *GetAgentSessionConfigResponseBodyJsonRpcResponseResultConfigOptionsOptions) GetName() *string {
	return s.Name
}

func (s *GetAgentSessionConfigResponseBodyJsonRpcResponseResultConfigOptionsOptions) GetValue() *string {
	return s.Value
}

func (s *GetAgentSessionConfigResponseBodyJsonRpcResponseResultConfigOptionsOptions) SetName(v string) *GetAgentSessionConfigResponseBodyJsonRpcResponseResultConfigOptionsOptions {
	s.Name = &v
	return s
}

func (s *GetAgentSessionConfigResponseBodyJsonRpcResponseResultConfigOptionsOptions) SetValue(v string) *GetAgentSessionConfigResponseBodyJsonRpcResponseResultConfigOptionsOptions {
	s.Value = &v
	return s
}

func (s *GetAgentSessionConfigResponseBodyJsonRpcResponseResultConfigOptionsOptions) Validate() error {
	return dara.Validate(s)
}

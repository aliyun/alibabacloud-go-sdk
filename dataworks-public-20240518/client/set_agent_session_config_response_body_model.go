// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSetAgentSessionConfigResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetJsonRpcResponse(v *SetAgentSessionConfigResponseBodyJsonRpcResponse) *SetAgentSessionConfigResponseBody
	GetJsonRpcResponse() *SetAgentSessionConfigResponseBodyJsonRpcResponse
	SetRequestId(v string) *SetAgentSessionConfigResponseBody
	GetRequestId() *string
}

type SetAgentSessionConfigResponseBody struct {
	// The JSON-RPC response.
	JsonRpcResponse *SetAgentSessionConfigResponseBodyJsonRpcResponse `json:"JsonRpcResponse,omitempty" xml:"JsonRpcResponse,omitempty" type:"Struct"`
	// The request ID.
	//
	// example:
	//
	// 01A0B6E0-E005-1465-B5DE-5CD17677426F
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s SetAgentSessionConfigResponseBody) String() string {
	return dara.Prettify(s)
}

func (s SetAgentSessionConfigResponseBody) GoString() string {
	return s.String()
}

func (s *SetAgentSessionConfigResponseBody) GetJsonRpcResponse() *SetAgentSessionConfigResponseBodyJsonRpcResponse {
	return s.JsonRpcResponse
}

func (s *SetAgentSessionConfigResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *SetAgentSessionConfigResponseBody) SetJsonRpcResponse(v *SetAgentSessionConfigResponseBodyJsonRpcResponse) *SetAgentSessionConfigResponseBody {
	s.JsonRpcResponse = v
	return s
}

func (s *SetAgentSessionConfigResponseBody) SetRequestId(v string) *SetAgentSessionConfigResponseBody {
	s.RequestId = &v
	return s
}

func (s *SetAgentSessionConfigResponseBody) Validate() error {
	if s.JsonRpcResponse != nil {
		if err := s.JsonRpcResponse.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type SetAgentSessionConfigResponseBodyJsonRpcResponse struct {
	// The ID of the caller request.
	//
	// example:
	//
	// session-config-set-001
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// The JSON-RPC version.
	//
	// example:
	//
	// 2.0
	Jsonrpc *string `json:"Jsonrpc,omitempty" xml:"Jsonrpc,omitempty"`
	// The current session configuration.
	Result *SetAgentSessionConfigResponseBodyJsonRpcResponseResult `json:"Result,omitempty" xml:"Result,omitempty" type:"Struct"`
	// The UNIX timestamp. Unit: milliseconds.
	//
	// example:
	//
	// 1789549200000
	Timestamp *int64 `json:"Timestamp,omitempty" xml:"Timestamp,omitempty"`
}

func (s SetAgentSessionConfigResponseBodyJsonRpcResponse) String() string {
	return dara.Prettify(s)
}

func (s SetAgentSessionConfigResponseBodyJsonRpcResponse) GoString() string {
	return s.String()
}

func (s *SetAgentSessionConfigResponseBodyJsonRpcResponse) GetId() *string {
	return s.Id
}

func (s *SetAgentSessionConfigResponseBodyJsonRpcResponse) GetJsonrpc() *string {
	return s.Jsonrpc
}

func (s *SetAgentSessionConfigResponseBodyJsonRpcResponse) GetResult() *SetAgentSessionConfigResponseBodyJsonRpcResponseResult {
	return s.Result
}

func (s *SetAgentSessionConfigResponseBodyJsonRpcResponse) GetTimestamp() *int64 {
	return s.Timestamp
}

func (s *SetAgentSessionConfigResponseBodyJsonRpcResponse) SetId(v string) *SetAgentSessionConfigResponseBodyJsonRpcResponse {
	s.Id = &v
	return s
}

func (s *SetAgentSessionConfigResponseBodyJsonRpcResponse) SetJsonrpc(v string) *SetAgentSessionConfigResponseBodyJsonRpcResponse {
	s.Jsonrpc = &v
	return s
}

func (s *SetAgentSessionConfigResponseBodyJsonRpcResponse) SetResult(v *SetAgentSessionConfigResponseBodyJsonRpcResponseResult) *SetAgentSessionConfigResponseBodyJsonRpcResponse {
	s.Result = v
	return s
}

func (s *SetAgentSessionConfigResponseBodyJsonRpcResponse) SetTimestamp(v int64) *SetAgentSessionConfigResponseBodyJsonRpcResponse {
	s.Timestamp = &v
	return s
}

func (s *SetAgentSessionConfigResponseBodyJsonRpcResponse) Validate() error {
	if s.Result != nil {
		if err := s.Result.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type SetAgentSessionConfigResponseBodyJsonRpcResponseResult struct {
	// The modes and reasoning effort levels reported by the current runtime and supported by the operation. These options vary with the model. If no complete candidates are available, the corresponding items are omitted. If all items are missing, this field is omitted. Refresh the options based on the latest response each time. To query model candidates, call ListAgentModels.
	ConfigOptions []*SetAgentSessionConfigResponseBodyJsonRpcResponseResultConfigOptions `json:"ConfigOptions,omitempty" xml:"ConfigOptions,omitempty" type:"Repeated"`
	// The current execution mode. This field is omitted if the value is not provided at runtime.
	//
	// example:
	//
	// plan
	Mode *string `json:"Mode,omitempty" xml:"Mode,omitempty"`
	// The ID of the effective model. This value corresponds to the ModelId returned by ListAgentModels. When specifying a model in InitialConfigOptions, set the Model field to this value.
	//
	// example:
	//
	// qwen3.8-max
	ModelId *string `json:"ModelId,omitempty" xml:"ModelId,omitempty"`
	// The effective reasoning effort. This field is omitted if the value is not provided at runtime. After a model switch, the actual value returned in this response prevails.
	//
	// example:
	//
	// medium
	ReasoningEffort *string `json:"ReasoningEffort,omitempty" xml:"ReasoningEffort,omitempty"`
}

func (s SetAgentSessionConfigResponseBodyJsonRpcResponseResult) String() string {
	return dara.Prettify(s)
}

func (s SetAgentSessionConfigResponseBodyJsonRpcResponseResult) GoString() string {
	return s.String()
}

func (s *SetAgentSessionConfigResponseBodyJsonRpcResponseResult) GetConfigOptions() []*SetAgentSessionConfigResponseBodyJsonRpcResponseResultConfigOptions {
	return s.ConfigOptions
}

func (s *SetAgentSessionConfigResponseBodyJsonRpcResponseResult) GetMode() *string {
	return s.Mode
}

func (s *SetAgentSessionConfigResponseBodyJsonRpcResponseResult) GetModelId() *string {
	return s.ModelId
}

func (s *SetAgentSessionConfigResponseBodyJsonRpcResponseResult) GetReasoningEffort() *string {
	return s.ReasoningEffort
}

func (s *SetAgentSessionConfigResponseBodyJsonRpcResponseResult) SetConfigOptions(v []*SetAgentSessionConfigResponseBodyJsonRpcResponseResultConfigOptions) *SetAgentSessionConfigResponseBodyJsonRpcResponseResult {
	s.ConfigOptions = v
	return s
}

func (s *SetAgentSessionConfigResponseBodyJsonRpcResponseResult) SetMode(v string) *SetAgentSessionConfigResponseBodyJsonRpcResponseResult {
	s.Mode = &v
	return s
}

func (s *SetAgentSessionConfigResponseBodyJsonRpcResponseResult) SetModelId(v string) *SetAgentSessionConfigResponseBodyJsonRpcResponseResult {
	s.ModelId = &v
	return s
}

func (s *SetAgentSessionConfigResponseBodyJsonRpcResponseResult) SetReasoningEffort(v string) *SetAgentSessionConfigResponseBodyJsonRpcResponseResult {
	s.ReasoningEffort = &v
	return s
}

func (s *SetAgentSessionConfigResponseBodyJsonRpcResponseResult) Validate() error {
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

type SetAgentSessionConfigResponseBodyJsonRpcResponseResultConfigOptions struct {
	// The UI category. mode indicates the execution mode, and thought_level indicates the reasoning effort. This field is used only for display grouping.
	//
	// example:
	//
	// mode
	Category *string `json:"Category,omitempty" xml:"Category,omitempty"`
	// The current selected value. This value is consistent with the corresponding effective field in the same response.
	//
	// example:
	//
	// plan
	CurrentValue *string `json:"CurrentValue,omitempty" xml:"CurrentValue,omitempty"`
	// The configuration ID. mode corresponds to Mode, and reasoningEffort corresponds to ReasoningEffort. Unrecognized IDs are ignored.
	//
	// example:
	//
	// mode
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// The candidate options for the current session. The options are returned in the runtime order and are still verified by the server during actual configuration.
	Options []*SetAgentSessionConfigResponseBodyJsonRpcResponseResultConfigOptionsOptions `json:"Options,omitempty" xml:"Options,omitempty" type:"Repeated"`
	// The configuration type. A value of select indicates single selection from candidate values.
	//
	// example:
	//
	// select
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s SetAgentSessionConfigResponseBodyJsonRpcResponseResultConfigOptions) String() string {
	return dara.Prettify(s)
}

func (s SetAgentSessionConfigResponseBodyJsonRpcResponseResultConfigOptions) GoString() string {
	return s.String()
}

func (s *SetAgentSessionConfigResponseBodyJsonRpcResponseResultConfigOptions) GetCategory() *string {
	return s.Category
}

func (s *SetAgentSessionConfigResponseBodyJsonRpcResponseResultConfigOptions) GetCurrentValue() *string {
	return s.CurrentValue
}

func (s *SetAgentSessionConfigResponseBodyJsonRpcResponseResultConfigOptions) GetId() *string {
	return s.Id
}

func (s *SetAgentSessionConfigResponseBodyJsonRpcResponseResultConfigOptions) GetOptions() []*SetAgentSessionConfigResponseBodyJsonRpcResponseResultConfigOptionsOptions {
	return s.Options
}

func (s *SetAgentSessionConfigResponseBodyJsonRpcResponseResultConfigOptions) GetType() *string {
	return s.Type
}

func (s *SetAgentSessionConfigResponseBodyJsonRpcResponseResultConfigOptions) SetCategory(v string) *SetAgentSessionConfigResponseBodyJsonRpcResponseResultConfigOptions {
	s.Category = &v
	return s
}

func (s *SetAgentSessionConfigResponseBodyJsonRpcResponseResultConfigOptions) SetCurrentValue(v string) *SetAgentSessionConfigResponseBodyJsonRpcResponseResultConfigOptions {
	s.CurrentValue = &v
	return s
}

func (s *SetAgentSessionConfigResponseBodyJsonRpcResponseResultConfigOptions) SetId(v string) *SetAgentSessionConfigResponseBodyJsonRpcResponseResultConfigOptions {
	s.Id = &v
	return s
}

func (s *SetAgentSessionConfigResponseBodyJsonRpcResponseResultConfigOptions) SetOptions(v []*SetAgentSessionConfigResponseBodyJsonRpcResponseResultConfigOptionsOptions) *SetAgentSessionConfigResponseBodyJsonRpcResponseResultConfigOptions {
	s.Options = v
	return s
}

func (s *SetAgentSessionConfigResponseBodyJsonRpcResponseResultConfigOptions) SetType(v string) *SetAgentSessionConfigResponseBodyJsonRpcResponseResultConfigOptions {
	s.Type = &v
	return s
}

func (s *SetAgentSessionConfigResponseBodyJsonRpcResponseResultConfigOptions) Validate() error {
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

type SetAgentSessionConfigResponseBodyJsonRpcResponseResultConfigOptionsOptions struct {
	// The display name. This field is used only for display purposes. If no name is provided at runtime, the candidate value is used.
	//
	// example:
	//
	// Plan
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The candidate value. Pass this value to the corresponding Mode or ReasoningEffort field during configuration.
	//
	// example:
	//
	// plan
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s SetAgentSessionConfigResponseBodyJsonRpcResponseResultConfigOptionsOptions) String() string {
	return dara.Prettify(s)
}

func (s SetAgentSessionConfigResponseBodyJsonRpcResponseResultConfigOptionsOptions) GoString() string {
	return s.String()
}

func (s *SetAgentSessionConfigResponseBodyJsonRpcResponseResultConfigOptionsOptions) GetName() *string {
	return s.Name
}

func (s *SetAgentSessionConfigResponseBodyJsonRpcResponseResultConfigOptionsOptions) GetValue() *string {
	return s.Value
}

func (s *SetAgentSessionConfigResponseBodyJsonRpcResponseResultConfigOptionsOptions) SetName(v string) *SetAgentSessionConfigResponseBodyJsonRpcResponseResultConfigOptionsOptions {
	s.Name = &v
	return s
}

func (s *SetAgentSessionConfigResponseBodyJsonRpcResponseResultConfigOptionsOptions) SetValue(v string) *SetAgentSessionConfigResponseBodyJsonRpcResponseResultConfigOptionsOptions {
	s.Value = &v
	return s
}

func (s *SetAgentSessionConfigResponseBodyJsonRpcResponseResultConfigOptionsOptions) Validate() error {
	return dara.Validate(s)
}

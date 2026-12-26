// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iPreviewAiModelSourceModelEndpointsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *PreviewAiModelSourceModelEndpointsResponseBody
	GetCode() *string
	SetData(v *PreviewAiModelSourceModelEndpointsResponseBodyData) *PreviewAiModelSourceModelEndpointsResponseBody
	GetData() *PreviewAiModelSourceModelEndpointsResponseBodyData
	SetMessage(v string) *PreviewAiModelSourceModelEndpointsResponseBody
	GetMessage() *string
	SetRequestId(v string) *PreviewAiModelSourceModelEndpointsResponseBody
	GetRequestId() *string
}

type PreviewAiModelSourceModelEndpointsResponseBody struct {
	// The result code for the request.
	//
	// example:
	//
	// Ok
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The preview results. Previewing does not modify model cards or publish APIs.
	Data *PreviewAiModelSourceModelEndpointsResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The description of the request processing result.
	//
	// example:
	//
	// success
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// The unique identifier of the request.
	//
	// example:
	//
	// 01234567-89AB-4CDE-8F01-23456789ABCD
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s PreviewAiModelSourceModelEndpointsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s PreviewAiModelSourceModelEndpointsResponseBody) GoString() string {
	return s.String()
}

func (s *PreviewAiModelSourceModelEndpointsResponseBody) GetCode() *string {
	return s.Code
}

func (s *PreviewAiModelSourceModelEndpointsResponseBody) GetData() *PreviewAiModelSourceModelEndpointsResponseBodyData {
	return s.Data
}

func (s *PreviewAiModelSourceModelEndpointsResponseBody) GetMessage() *string {
	return s.Message
}

func (s *PreviewAiModelSourceModelEndpointsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *PreviewAiModelSourceModelEndpointsResponseBody) SetCode(v string) *PreviewAiModelSourceModelEndpointsResponseBody {
	s.Code = &v
	return s
}

func (s *PreviewAiModelSourceModelEndpointsResponseBody) SetData(v *PreviewAiModelSourceModelEndpointsResponseBodyData) *PreviewAiModelSourceModelEndpointsResponseBody {
	s.Data = v
	return s
}

func (s *PreviewAiModelSourceModelEndpointsResponseBody) SetMessage(v string) *PreviewAiModelSourceModelEndpointsResponseBody {
	s.Message = &v
	return s
}

func (s *PreviewAiModelSourceModelEndpointsResponseBody) SetRequestId(v string) *PreviewAiModelSourceModelEndpointsResponseBody {
	s.RequestId = &v
	return s
}

func (s *PreviewAiModelSourceModelEndpointsResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type PreviewAiModelSourceModelEndpointsResponseBodyData struct {
	// Indicates whether this is a draft preview. Draft results are for display only. Re-preview after binding the model source.
	Draft *bool `json:"draft,omitempty" xml:"draft,omitempty"`
	// The model endpoint preview results returned in the order of the request.
	Items []*PreviewAiModelSourceModelEndpointsResponseBodyDataItems `json:"items,omitempty" xml:"items,omitempty" type:"Repeated"`
}

func (s PreviewAiModelSourceModelEndpointsResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s PreviewAiModelSourceModelEndpointsResponseBodyData) GoString() string {
	return s.String()
}

func (s *PreviewAiModelSourceModelEndpointsResponseBodyData) GetDraft() *bool {
	return s.Draft
}

func (s *PreviewAiModelSourceModelEndpointsResponseBodyData) GetItems() []*PreviewAiModelSourceModelEndpointsResponseBodyDataItems {
	return s.Items
}

func (s *PreviewAiModelSourceModelEndpointsResponseBodyData) SetDraft(v bool) *PreviewAiModelSourceModelEndpointsResponseBodyData {
	s.Draft = &v
	return s
}

func (s *PreviewAiModelSourceModelEndpointsResponseBodyData) SetItems(v []*PreviewAiModelSourceModelEndpointsResponseBodyDataItems) *PreviewAiModelSourceModelEndpointsResponseBodyData {
	s.Items = v
	return s
}

func (s *PreviewAiModelSourceModelEndpointsResponseBodyData) Validate() error {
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

type PreviewAiModelSourceModelEndpointsResponseBodyDataItems struct {
	// The candidate endpoints added compared to the current model card.
	Added []*PreviewAiModelSourceModelEndpointsResponseBodyDataItemsAdded `json:"added,omitempty" xml:"added,omitempty" type:"Repeated"`
	// The candidate endpoints available for the current model and connection. Only converted endpoints include convertTo.
	AvailablePaths []*PreviewAiModelSourceModelEndpointsResponseBodyDataItemsAvailablePaths `json:"availablePaths,omitempty" xml:"availablePaths,omitempty" type:"Repeated"`
	// The basis for capability confirmation after binding the model source. Pass expectedEndpointBasis as is when saving the new declaration. Re-preview if it expires.
	//
	// example:
	//
	// c3a9ef417bd28e6081f502db7a3649eaf2b804cd93a16f7e48d5b03cb7926ef1
	EndpointBasis *string `json:"endpointBasis,omitempty" xml:"endpointBasis,omitempty"`
	// The endpoint declaration version generated during preview. Version 2 distinguishes between native and converted calls.
	//
	// example:
	//
	// 2
	EndpointSchemaVersion *int32 `json:"endpointSchemaVersion,omitempty" xml:"endpointSchemaVersion,omitempty"`
	// The invocation mode for Messages. native indicates native mode, and convert indicates conversion mode. Omitted when unavailable.
	//
	// example:
	//
	// convert
	MessagesMode *string `json:"messagesMode,omitempty" xml:"messagesMode,omitempty"`
	// Indicates whether a declaration version upgrade or invocation mode change occurred when both the old and new declarations include Messages.
	MessagesModeChanged *bool `json:"messagesModeChanged,omitempty" xml:"messagesModeChanged,omitempty"`
	// The reason why Messages is unavailable or connection information is pending confirmation.
	//
	// example:
	//
	// messages_binding_unconfirmed
	MessagesReason *string `json:"messagesReason,omitempty" xml:"messagesReason,omitempty"`
	// The ID of the existing model card. Omitted when previewing by model name.
	//
	// example:
	//
	// msc-d00000000000000000000
	ModelCardId *string `json:"modelCardId,omitempty" xml:"modelCardId,omitempty"`
	// The name of the model.
	//
	// example:
	//
	// doubao-seed-2-1-lite-260915
	ModelName *string `json:"modelName,omitempty" xml:"modelName,omitempty"`
	// The API routes that reference this model card and their statuses, used to confirm the impact of changes.
	References []*PreviewAiModelSourceModelEndpointsResponseBodyDataItemsReferences `json:"references,omitempty" xml:"references,omitempty" type:"Repeated"`
	// The endpoints declared in the current model card that are no longer available.
	Removed []*PreviewAiModelSourceModelEndpointsResponseBodyDataItemsRemoved `json:"removed,omitempty" xml:"removed,omitempty" type:"Repeated"`
	// The version number of the existing model card during preview. Used for concurrency validation during updates.
	//
	// example:
	//
	// 1
	Version *int64 `json:"version,omitempty" xml:"version,omitempty"`
}

func (s PreviewAiModelSourceModelEndpointsResponseBodyDataItems) String() string {
	return dara.Prettify(s)
}

func (s PreviewAiModelSourceModelEndpointsResponseBodyDataItems) GoString() string {
	return s.String()
}

func (s *PreviewAiModelSourceModelEndpointsResponseBodyDataItems) GetAdded() []*PreviewAiModelSourceModelEndpointsResponseBodyDataItemsAdded {
	return s.Added
}

func (s *PreviewAiModelSourceModelEndpointsResponseBodyDataItems) GetAvailablePaths() []*PreviewAiModelSourceModelEndpointsResponseBodyDataItemsAvailablePaths {
	return s.AvailablePaths
}

func (s *PreviewAiModelSourceModelEndpointsResponseBodyDataItems) GetEndpointBasis() *string {
	return s.EndpointBasis
}

func (s *PreviewAiModelSourceModelEndpointsResponseBodyDataItems) GetEndpointSchemaVersion() *int32 {
	return s.EndpointSchemaVersion
}

func (s *PreviewAiModelSourceModelEndpointsResponseBodyDataItems) GetMessagesMode() *string {
	return s.MessagesMode
}

func (s *PreviewAiModelSourceModelEndpointsResponseBodyDataItems) GetMessagesModeChanged() *bool {
	return s.MessagesModeChanged
}

func (s *PreviewAiModelSourceModelEndpointsResponseBodyDataItems) GetMessagesReason() *string {
	return s.MessagesReason
}

func (s *PreviewAiModelSourceModelEndpointsResponseBodyDataItems) GetModelCardId() *string {
	return s.ModelCardId
}

func (s *PreviewAiModelSourceModelEndpointsResponseBodyDataItems) GetModelName() *string {
	return s.ModelName
}

func (s *PreviewAiModelSourceModelEndpointsResponseBodyDataItems) GetReferences() []*PreviewAiModelSourceModelEndpointsResponseBodyDataItemsReferences {
	return s.References
}

func (s *PreviewAiModelSourceModelEndpointsResponseBodyDataItems) GetRemoved() []*PreviewAiModelSourceModelEndpointsResponseBodyDataItemsRemoved {
	return s.Removed
}

func (s *PreviewAiModelSourceModelEndpointsResponseBodyDataItems) GetVersion() *int64 {
	return s.Version
}

func (s *PreviewAiModelSourceModelEndpointsResponseBodyDataItems) SetAdded(v []*PreviewAiModelSourceModelEndpointsResponseBodyDataItemsAdded) *PreviewAiModelSourceModelEndpointsResponseBodyDataItems {
	s.Added = v
	return s
}

func (s *PreviewAiModelSourceModelEndpointsResponseBodyDataItems) SetAvailablePaths(v []*PreviewAiModelSourceModelEndpointsResponseBodyDataItemsAvailablePaths) *PreviewAiModelSourceModelEndpointsResponseBodyDataItems {
	s.AvailablePaths = v
	return s
}

func (s *PreviewAiModelSourceModelEndpointsResponseBodyDataItems) SetEndpointBasis(v string) *PreviewAiModelSourceModelEndpointsResponseBodyDataItems {
	s.EndpointBasis = &v
	return s
}

func (s *PreviewAiModelSourceModelEndpointsResponseBodyDataItems) SetEndpointSchemaVersion(v int32) *PreviewAiModelSourceModelEndpointsResponseBodyDataItems {
	s.EndpointSchemaVersion = &v
	return s
}

func (s *PreviewAiModelSourceModelEndpointsResponseBodyDataItems) SetMessagesMode(v string) *PreviewAiModelSourceModelEndpointsResponseBodyDataItems {
	s.MessagesMode = &v
	return s
}

func (s *PreviewAiModelSourceModelEndpointsResponseBodyDataItems) SetMessagesModeChanged(v bool) *PreviewAiModelSourceModelEndpointsResponseBodyDataItems {
	s.MessagesModeChanged = &v
	return s
}

func (s *PreviewAiModelSourceModelEndpointsResponseBodyDataItems) SetMessagesReason(v string) *PreviewAiModelSourceModelEndpointsResponseBodyDataItems {
	s.MessagesReason = &v
	return s
}

func (s *PreviewAiModelSourceModelEndpointsResponseBodyDataItems) SetModelCardId(v string) *PreviewAiModelSourceModelEndpointsResponseBodyDataItems {
	s.ModelCardId = &v
	return s
}

func (s *PreviewAiModelSourceModelEndpointsResponseBodyDataItems) SetModelName(v string) *PreviewAiModelSourceModelEndpointsResponseBodyDataItems {
	s.ModelName = &v
	return s
}

func (s *PreviewAiModelSourceModelEndpointsResponseBodyDataItems) SetReferences(v []*PreviewAiModelSourceModelEndpointsResponseBodyDataItemsReferences) *PreviewAiModelSourceModelEndpointsResponseBodyDataItems {
	s.References = v
	return s
}

func (s *PreviewAiModelSourceModelEndpointsResponseBodyDataItems) SetRemoved(v []*PreviewAiModelSourceModelEndpointsResponseBodyDataItemsRemoved) *PreviewAiModelSourceModelEndpointsResponseBodyDataItems {
	s.Removed = v
	return s
}

func (s *PreviewAiModelSourceModelEndpointsResponseBodyDataItems) SetVersion(v int64) *PreviewAiModelSourceModelEndpointsResponseBodyDataItems {
	s.Version = &v
	return s
}

func (s *PreviewAiModelSourceModelEndpointsResponseBodyDataItems) Validate() error {
	if s.Added != nil {
		for _, item := range s.Added {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.AvailablePaths != nil {
		for _, item := range s.AvailablePaths {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.References != nil {
		for _, item := range s.References {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Removed != nil {
		for _, item := range s.Removed {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type PreviewAiModelSourceModelEndpointsResponseBodyDataItemsAdded struct {
	// The conversion target path. Populated with /v1/chat/completions only during new Messages conversion.
	//
	// example:
	//
	// /v1/chat/completions
	ConvertTo *string `json:"convertTo,omitempty" xml:"convertTo,omitempty"`
	// The request path added relative to the current declaration of the model card.
	//
	// example:
	//
	// /v1/messages
	Path *string `json:"path,omitempty" xml:"path,omitempty"`
	// The client-facing protocol type of the added endpoint.
	//
	// example:
	//
	// AnthropicCompatible
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s PreviewAiModelSourceModelEndpointsResponseBodyDataItemsAdded) String() string {
	return dara.Prettify(s)
}

func (s PreviewAiModelSourceModelEndpointsResponseBodyDataItemsAdded) GoString() string {
	return s.String()
}

func (s *PreviewAiModelSourceModelEndpointsResponseBodyDataItemsAdded) GetConvertTo() *string {
	return s.ConvertTo
}

func (s *PreviewAiModelSourceModelEndpointsResponseBodyDataItemsAdded) GetPath() *string {
	return s.Path
}

func (s *PreviewAiModelSourceModelEndpointsResponseBodyDataItemsAdded) GetType() *string {
	return s.Type
}

func (s *PreviewAiModelSourceModelEndpointsResponseBodyDataItemsAdded) SetConvertTo(v string) *PreviewAiModelSourceModelEndpointsResponseBodyDataItemsAdded {
	s.ConvertTo = &v
	return s
}

func (s *PreviewAiModelSourceModelEndpointsResponseBodyDataItemsAdded) SetPath(v string) *PreviewAiModelSourceModelEndpointsResponseBodyDataItemsAdded {
	s.Path = &v
	return s
}

func (s *PreviewAiModelSourceModelEndpointsResponseBodyDataItemsAdded) SetType(v string) *PreviewAiModelSourceModelEndpointsResponseBodyDataItemsAdded {
	s.Type = &v
	return s
}

func (s *PreviewAiModelSourceModelEndpointsResponseBodyDataItemsAdded) Validate() error {
	return dara.Validate(s)
}

type PreviewAiModelSourceModelEndpointsResponseBodyDataItemsAvailablePaths struct {
	// The conversion target path. Populated with /v1/chat/completions only during new Messages conversion.
	//
	// example:
	//
	// /v1/chat/completions
	ConvertTo *string `json:"convertTo,omitempty" xml:"convertTo,omitempty"`
	// The request path supported by the current model and connection.
	//
	// example:
	//
	// /v1/messages
	Path *string `json:"path,omitempty" xml:"path,omitempty"`
	// The protocol type used by the client when calling this endpoint.
	//
	// example:
	//
	// AnthropicCompatible
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s PreviewAiModelSourceModelEndpointsResponseBodyDataItemsAvailablePaths) String() string {
	return dara.Prettify(s)
}

func (s PreviewAiModelSourceModelEndpointsResponseBodyDataItemsAvailablePaths) GoString() string {
	return s.String()
}

func (s *PreviewAiModelSourceModelEndpointsResponseBodyDataItemsAvailablePaths) GetConvertTo() *string {
	return s.ConvertTo
}

func (s *PreviewAiModelSourceModelEndpointsResponseBodyDataItemsAvailablePaths) GetPath() *string {
	return s.Path
}

func (s *PreviewAiModelSourceModelEndpointsResponseBodyDataItemsAvailablePaths) GetType() *string {
	return s.Type
}

func (s *PreviewAiModelSourceModelEndpointsResponseBodyDataItemsAvailablePaths) SetConvertTo(v string) *PreviewAiModelSourceModelEndpointsResponseBodyDataItemsAvailablePaths {
	s.ConvertTo = &v
	return s
}

func (s *PreviewAiModelSourceModelEndpointsResponseBodyDataItemsAvailablePaths) SetPath(v string) *PreviewAiModelSourceModelEndpointsResponseBodyDataItemsAvailablePaths {
	s.Path = &v
	return s
}

func (s *PreviewAiModelSourceModelEndpointsResponseBodyDataItemsAvailablePaths) SetType(v string) *PreviewAiModelSourceModelEndpointsResponseBodyDataItemsAvailablePaths {
	s.Type = &v
	return s
}

func (s *PreviewAiModelSourceModelEndpointsResponseBodyDataItemsAvailablePaths) Validate() error {
	return dara.Validate(s)
}

type PreviewAiModelSourceModelEndpointsResponseBodyDataItemsReferences struct {
	// The ID of the API that references this model card.
	//
	// example:
	//
	// api-d00000000000000000000
	ApiId *string `json:"apiId,omitempty" xml:"apiId,omitempty"`
	// The ID of the logical model that references this model card.
	//
	// example:
	//
	// vm-d00000000000000000000
	LogicalModelId *string `json:"logicalModelId,omitempty" xml:"logicalModelId,omitempty"`
	// The ID of the referenced model card from the model source.
	//
	// example:
	//
	// msc-d00000000000000000000
	ModelCardId *string `json:"modelCardId,omitempty" xml:"modelCardId,omitempty"`
	// The ID of the referenced object. When objectType is LogicalModel, the value is the logical model ID.
	//
	// example:
	//
	// vm-d00000000000000000000
	ObjectId *string `json:"objectId,omitempty" xml:"objectId,omitempty"`
	// The object type used to locate new LogicalModel references. Omitted for legacy API references.
	//
	// example:
	//
	// LogicalModel
	ObjectType *string `json:"objectType,omitempty" xml:"objectType,omitempty"`
	// The role of the model card in the reference. SelectedModel indicates a directly selected model, Target indicates the target of a logical model, Fallback indicates a fallback model, and Service indicates a service reference.
	//
	// example:
	//
	// Target
	Role *string `json:"role,omitempty" xml:"role,omitempty"`
	// The ID of the publish route entry for the published routing that references this model card.
	//
	// example:
	//
	// route-d00000000000000000000
	RouteId *string `json:"routeId,omitempty" xml:"routeId,omitempty"`
	// The ID of the corresponding service when the model is referenced through a service.
	//
	// example:
	//
	// svc-d00000000000000000000
	ServiceId *string `json:"serviceId,omitempty" xml:"serviceId,omitempty"`
	// The configuration state of the reference. Draft indicates a draft state, and Published indicates a published state.
	//
	// example:
	//
	// Published
	State *string `json:"state,omitempty" xml:"state,omitempty"`
}

func (s PreviewAiModelSourceModelEndpointsResponseBodyDataItemsReferences) String() string {
	return dara.Prettify(s)
}

func (s PreviewAiModelSourceModelEndpointsResponseBodyDataItemsReferences) GoString() string {
	return s.String()
}

func (s *PreviewAiModelSourceModelEndpointsResponseBodyDataItemsReferences) GetApiId() *string {
	return s.ApiId
}

func (s *PreviewAiModelSourceModelEndpointsResponseBodyDataItemsReferences) GetLogicalModelId() *string {
	return s.LogicalModelId
}

func (s *PreviewAiModelSourceModelEndpointsResponseBodyDataItemsReferences) GetModelCardId() *string {
	return s.ModelCardId
}

func (s *PreviewAiModelSourceModelEndpointsResponseBodyDataItemsReferences) GetObjectId() *string {
	return s.ObjectId
}

func (s *PreviewAiModelSourceModelEndpointsResponseBodyDataItemsReferences) GetObjectType() *string {
	return s.ObjectType
}

func (s *PreviewAiModelSourceModelEndpointsResponseBodyDataItemsReferences) GetRole() *string {
	return s.Role
}

func (s *PreviewAiModelSourceModelEndpointsResponseBodyDataItemsReferences) GetRouteId() *string {
	return s.RouteId
}

func (s *PreviewAiModelSourceModelEndpointsResponseBodyDataItemsReferences) GetServiceId() *string {
	return s.ServiceId
}

func (s *PreviewAiModelSourceModelEndpointsResponseBodyDataItemsReferences) GetState() *string {
	return s.State
}

func (s *PreviewAiModelSourceModelEndpointsResponseBodyDataItemsReferences) SetApiId(v string) *PreviewAiModelSourceModelEndpointsResponseBodyDataItemsReferences {
	s.ApiId = &v
	return s
}

func (s *PreviewAiModelSourceModelEndpointsResponseBodyDataItemsReferences) SetLogicalModelId(v string) *PreviewAiModelSourceModelEndpointsResponseBodyDataItemsReferences {
	s.LogicalModelId = &v
	return s
}

func (s *PreviewAiModelSourceModelEndpointsResponseBodyDataItemsReferences) SetModelCardId(v string) *PreviewAiModelSourceModelEndpointsResponseBodyDataItemsReferences {
	s.ModelCardId = &v
	return s
}

func (s *PreviewAiModelSourceModelEndpointsResponseBodyDataItemsReferences) SetObjectId(v string) *PreviewAiModelSourceModelEndpointsResponseBodyDataItemsReferences {
	s.ObjectId = &v
	return s
}

func (s *PreviewAiModelSourceModelEndpointsResponseBodyDataItemsReferences) SetObjectType(v string) *PreviewAiModelSourceModelEndpointsResponseBodyDataItemsReferences {
	s.ObjectType = &v
	return s
}

func (s *PreviewAiModelSourceModelEndpointsResponseBodyDataItemsReferences) SetRole(v string) *PreviewAiModelSourceModelEndpointsResponseBodyDataItemsReferences {
	s.Role = &v
	return s
}

func (s *PreviewAiModelSourceModelEndpointsResponseBodyDataItemsReferences) SetRouteId(v string) *PreviewAiModelSourceModelEndpointsResponseBodyDataItemsReferences {
	s.RouteId = &v
	return s
}

func (s *PreviewAiModelSourceModelEndpointsResponseBodyDataItemsReferences) SetServiceId(v string) *PreviewAiModelSourceModelEndpointsResponseBodyDataItemsReferences {
	s.ServiceId = &v
	return s
}

func (s *PreviewAiModelSourceModelEndpointsResponseBodyDataItemsReferences) SetState(v string) *PreviewAiModelSourceModelEndpointsResponseBodyDataItemsReferences {
	s.State = &v
	return s
}

func (s *PreviewAiModelSourceModelEndpointsResponseBodyDataItemsReferences) Validate() error {
	return dara.Validate(s)
}

type PreviewAiModelSourceModelEndpointsResponseBodyDataItemsRemoved struct {
	// The conversion target path. Populated with /v1/chat/completions only during new Messages conversion.
	//
	// example:
	//
	// /v1/chat/completions
	ConvertTo *string `json:"convertTo,omitempty" xml:"convertTo,omitempty"`
	// The request path declared in the model card that is no longer available.
	//
	// example:
	//
	// /v1/messages
	Path *string `json:"path,omitempty" xml:"path,omitempty"`
	// The client protocol type originally used by the endpoint that is no longer available.
	//
	// example:
	//
	// AnthropicCompatible
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s PreviewAiModelSourceModelEndpointsResponseBodyDataItemsRemoved) String() string {
	return dara.Prettify(s)
}

func (s PreviewAiModelSourceModelEndpointsResponseBodyDataItemsRemoved) GoString() string {
	return s.String()
}

func (s *PreviewAiModelSourceModelEndpointsResponseBodyDataItemsRemoved) GetConvertTo() *string {
	return s.ConvertTo
}

func (s *PreviewAiModelSourceModelEndpointsResponseBodyDataItemsRemoved) GetPath() *string {
	return s.Path
}

func (s *PreviewAiModelSourceModelEndpointsResponseBodyDataItemsRemoved) GetType() *string {
	return s.Type
}

func (s *PreviewAiModelSourceModelEndpointsResponseBodyDataItemsRemoved) SetConvertTo(v string) *PreviewAiModelSourceModelEndpointsResponseBodyDataItemsRemoved {
	s.ConvertTo = &v
	return s
}

func (s *PreviewAiModelSourceModelEndpointsResponseBodyDataItemsRemoved) SetPath(v string) *PreviewAiModelSourceModelEndpointsResponseBodyDataItemsRemoved {
	s.Path = &v
	return s
}

func (s *PreviewAiModelSourceModelEndpointsResponseBodyDataItemsRemoved) SetType(v string) *PreviewAiModelSourceModelEndpointsResponseBodyDataItemsRemoved {
	s.Type = &v
	return s
}

func (s *PreviewAiModelSourceModelEndpointsResponseBodyDataItemsRemoved) Validate() error {
	return dara.Validate(s)
}

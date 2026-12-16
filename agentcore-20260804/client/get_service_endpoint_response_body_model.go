// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetServiceEndpointResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *GetServiceEndpointResponseBody
	GetCode() *string
	SetData(v *GetServiceEndpointResponseBodyData) *GetServiceEndpointResponseBody
	GetData() *GetServiceEndpointResponseBodyData
	SetHttpStatusCode(v int32) *GetServiceEndpointResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *GetServiceEndpointResponseBody
	GetMessage() *string
	SetRequestId(v string) *GetServiceEndpointResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *GetServiceEndpointResponseBody
	GetSuccess() *bool
}

type GetServiceEndpointResponseBody struct {
	// The business status code.
	//
	// example:
	//
	// SUCCESS
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The service endpoint details.
	Data *GetServiceEndpointResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The HTTP status code.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"httpStatusCode,omitempty" xml:"httpStatusCode,omitempty"`
	// The response message. Returns an error description if the request fails.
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
	Success *bool `json:"success,omitempty" xml:"success,omitempty"`
}

func (s GetServiceEndpointResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetServiceEndpointResponseBody) GoString() string {
	return s.String()
}

func (s *GetServiceEndpointResponseBody) GetCode() *string {
	return s.Code
}

func (s *GetServiceEndpointResponseBody) GetData() *GetServiceEndpointResponseBodyData {
	return s.Data
}

func (s *GetServiceEndpointResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *GetServiceEndpointResponseBody) GetMessage() *string {
	return s.Message
}

func (s *GetServiceEndpointResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetServiceEndpointResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *GetServiceEndpointResponseBody) SetCode(v string) *GetServiceEndpointResponseBody {
	s.Code = &v
	return s
}

func (s *GetServiceEndpointResponseBody) SetData(v *GetServiceEndpointResponseBodyData) *GetServiceEndpointResponseBody {
	s.Data = v
	return s
}

func (s *GetServiceEndpointResponseBody) SetHttpStatusCode(v int32) *GetServiceEndpointResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *GetServiceEndpointResponseBody) SetMessage(v string) *GetServiceEndpointResponseBody {
	s.Message = &v
	return s
}

func (s *GetServiceEndpointResponseBody) SetRequestId(v string) *GetServiceEndpointResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetServiceEndpointResponseBody) SetSuccess(v bool) *GetServiceEndpointResponseBody {
	s.Success = &v
	return s
}

func (s *GetServiceEndpointResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetServiceEndpointResponseBodyData struct {
	// The list of access URLs for the service endpoint.
	AccessUrls []*GetServiceEndpointResponseBodyDataAccessUrls `json:"accessUrls,omitempty" xml:"accessUrls,omitempty" type:"Repeated"`
	// The authentication configuration of the service endpoint.
	Authentication *GetServiceEndpointResponseBodyDataAuthentication `json:"authentication,omitempty" xml:"authentication,omitempty" type:"Struct"`
	// The creation time in UTC format compliant with RFC 3339.
	//
	// example:
	//
	// 2026-08-12T03:04:05Z
	CreatedAt *string `json:"createdAt,omitempty" xml:"createdAt,omitempty"`
	// The current number of instances. This parameter is read-only. For Get operations, it queries RM sandboxPhaseCounts.RUNNING based on the endpoint runtimeKey. For Create and Update operations, it returns null. The value is a non-negative integer. If statistics are unavailable, null is returned. This value is not replaced by baseline upper and lower limits, target quantities, or the READY state. Unavailable statistics do not block submission.
	//
	// if can be null:
	// true
	//
	// example:
	//
	// 2
	CurrentInstances *int32 `json:"currentInstances,omitempty" xml:"currentInstances,omitempty"`
	// Read-only and returned only in details. The console reads autoScalingStatus.effectiveLimits in the same RM detail request that queries the current number of instances. This indicates the upper and lower limits currently adopted by the RM, not the saved basic configuration or the actual number of instances. The value is null if it is not applicable, the running object does not exist, the identity does not match, the query fails, or the RM does not return a valid range. Configuration values are not used as substitutes, and this field is not used for edit backfill or submission.
	//
	// if can be null:
	// true
	//
	// example:
	//
	// {"minSandboxCount":8,"maxSandboxCount":20}
	EffectiveCapacity *GetServiceEndpointResponseBodyDataEffectiveCapacity `json:"effectiveCapacity,omitempty" xml:"effectiveCapacity,omitempty" type:"Struct"`
	// The result of combining publicAccessEnabled with the public inbound access upper limit of the workspace. The value is true only when both allow public inbound access. This parameter only indicates the policy target and does not mean that the public network entry has been published. The actual status is subject to accessUrls and status.
	EffectivePublicAccessEnabled *bool `json:"effectivePublicAccessEnabled,omitempty" xml:"effectivePublicAccessEnabled,omitempty"`
	// Used for edit backfill, not the current effective upper and lower limits or the actual number of instances. The Get operation preferentially returns the saved configuration. If no configuration is saved, an endpoint that supports elasticity backfills the basic values from the frozen configuration of the expected runtime or the bound version configuration when the runtime is not yet established. Successful publication is not required. The value is null if the source is temporarily unavailable or no applicable configuration exists, but the status and statusReason are still returned. The Create and Update operations return only the saved configuration, and the value is null if no configuration is saved. The historical basic capacity can exceed 100, and the read value is not truncated.
	//
	// if can be null:
	// true
	ElasticityPolicy *GetServiceEndpointResponseBodyDataElasticityPolicy `json:"elasticityPolicy,omitempty" xml:"elasticityPolicy,omitempty" type:"Struct"`
	// The type of the service endpoint. DEFAULT indicates a default endpoint created and maintained by the platform. NAMED indicates a named endpoint explicitly created by a user.
	//
	// example:
	//
	// NAMED
	EndpointType *string `json:"endpointType,omitempty" xml:"endpointType,omitempty"`
	// The name of the service endpoint. The name must be unique within the workspace and 1 to 128 characters in length.
	//
	// example:
	//
	// my-agent-endpoint
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The expected public inbound access status configured by the user on the service endpoint. For historical service endpoints where this parameter has not been configured, true is returned. This parameter only indicates the configuration expectation. The actual availability of the public IP address is subject to accessUrls and status.
	PublicAccessEnabled *bool `json:"publicAccessEnabled,omitempty" xml:"publicAccessEnabled,omitempty"`
	// The region ID of the service endpoint.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"regionId,omitempty" xml:"regionId,omitempty"`
	// The service endpoint ID.
	//
	// example:
	//
	// se-123456
	ServiceEndpointId *string `json:"serviceEndpointId,omitempty" xml:"serviceEndpointId,omitempty"`
	// Read-only details. Reads the Resource Manager (RM) once by the runtimeKey of this endpoint. The value is null if there is no independent runtime or the observation is unavailable. The items and effective limits used for waterline comparison must come from the same capacity range. Unaligned observation items are null, and 0 indicates that zero is actually observed.
	//
	// if can be null:
	// true
	SessionCapacity *GetServiceEndpointResponseBodyDataSessionCapacity `json:"sessionCapacity,omitempty" xml:"sessionCapacity,omitempty" type:"Struct"`
	// The status of the service endpoint. Valid values: CREATING, READY, UPDATING, DEGRADED, DISABLED, and DELETING.
	//
	// example:
	//
	// READY
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The reason for the service endpoint status. A specific reason is returned when the status is abnormal.
	//
	// example:
	//
	// ServiceEndpoint.Provider.Unavailable: no provider for the target type
	StatusReason *string `json:"statusReason,omitempty" xml:"statusReason,omitempty"`
	// The protocol types declared by the current effective agent version, such as agui, openai-chat-completion, or custom. The value is null if the current effective version cannot be determined.
	//
	// if can be null:
	// true
	//
	// example:
	//
	// ["agui","openai-chat-completion"]
	SupportedProtocols []*string `json:"supportedProtocols,omitempty" xml:"supportedProtocols,omitempty" type:"Repeated"`
	// The target routing configuration of the service endpoint.
	Target *GetServiceEndpointResponseBodyDataTarget `json:"target,omitempty" xml:"target,omitempty" type:"Struct"`
	// The time of the last modification in UTC format compliant with RFC 3339.
	//
	// example:
	//
	// 2026-08-12T03:04:05Z
	UpdatedAt *string `json:"updatedAt,omitempty" xml:"updatedAt,omitempty"`
	// The workspace ID.
	//
	// example:
	//
	// ws-123456
	WorkspaceId *string `json:"workspaceId,omitempty" xml:"workspaceId,omitempty"`
}

func (s GetServiceEndpointResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetServiceEndpointResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetServiceEndpointResponseBodyData) GetAccessUrls() []*GetServiceEndpointResponseBodyDataAccessUrls {
	return s.AccessUrls
}

func (s *GetServiceEndpointResponseBodyData) GetAuthentication() *GetServiceEndpointResponseBodyDataAuthentication {
	return s.Authentication
}

func (s *GetServiceEndpointResponseBodyData) GetCreatedAt() *string {
	return s.CreatedAt
}

func (s *GetServiceEndpointResponseBodyData) GetCurrentInstances() *int32 {
	return s.CurrentInstances
}

func (s *GetServiceEndpointResponseBodyData) GetEffectiveCapacity() *GetServiceEndpointResponseBodyDataEffectiveCapacity {
	return s.EffectiveCapacity
}

func (s *GetServiceEndpointResponseBodyData) GetEffectivePublicAccessEnabled() *bool {
	return s.EffectivePublicAccessEnabled
}

func (s *GetServiceEndpointResponseBodyData) GetElasticityPolicy() *GetServiceEndpointResponseBodyDataElasticityPolicy {
	return s.ElasticityPolicy
}

func (s *GetServiceEndpointResponseBodyData) GetEndpointType() *string {
	return s.EndpointType
}

func (s *GetServiceEndpointResponseBodyData) GetName() *string {
	return s.Name
}

func (s *GetServiceEndpointResponseBodyData) GetPublicAccessEnabled() *bool {
	return s.PublicAccessEnabled
}

func (s *GetServiceEndpointResponseBodyData) GetRegionId() *string {
	return s.RegionId
}

func (s *GetServiceEndpointResponseBodyData) GetServiceEndpointId() *string {
	return s.ServiceEndpointId
}

func (s *GetServiceEndpointResponseBodyData) GetSessionCapacity() *GetServiceEndpointResponseBodyDataSessionCapacity {
	return s.SessionCapacity
}

func (s *GetServiceEndpointResponseBodyData) GetStatus() *string {
	return s.Status
}

func (s *GetServiceEndpointResponseBodyData) GetStatusReason() *string {
	return s.StatusReason
}

func (s *GetServiceEndpointResponseBodyData) GetSupportedProtocols() []*string {
	return s.SupportedProtocols
}

func (s *GetServiceEndpointResponseBodyData) GetTarget() *GetServiceEndpointResponseBodyDataTarget {
	return s.Target
}

func (s *GetServiceEndpointResponseBodyData) GetUpdatedAt() *string {
	return s.UpdatedAt
}

func (s *GetServiceEndpointResponseBodyData) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *GetServiceEndpointResponseBodyData) SetAccessUrls(v []*GetServiceEndpointResponseBodyDataAccessUrls) *GetServiceEndpointResponseBodyData {
	s.AccessUrls = v
	return s
}

func (s *GetServiceEndpointResponseBodyData) SetAuthentication(v *GetServiceEndpointResponseBodyDataAuthentication) *GetServiceEndpointResponseBodyData {
	s.Authentication = v
	return s
}

func (s *GetServiceEndpointResponseBodyData) SetCreatedAt(v string) *GetServiceEndpointResponseBodyData {
	s.CreatedAt = &v
	return s
}

func (s *GetServiceEndpointResponseBodyData) SetCurrentInstances(v int32) *GetServiceEndpointResponseBodyData {
	s.CurrentInstances = &v
	return s
}

func (s *GetServiceEndpointResponseBodyData) SetEffectiveCapacity(v *GetServiceEndpointResponseBodyDataEffectiveCapacity) *GetServiceEndpointResponseBodyData {
	s.EffectiveCapacity = v
	return s
}

func (s *GetServiceEndpointResponseBodyData) SetEffectivePublicAccessEnabled(v bool) *GetServiceEndpointResponseBodyData {
	s.EffectivePublicAccessEnabled = &v
	return s
}

func (s *GetServiceEndpointResponseBodyData) SetElasticityPolicy(v *GetServiceEndpointResponseBodyDataElasticityPolicy) *GetServiceEndpointResponseBodyData {
	s.ElasticityPolicy = v
	return s
}

func (s *GetServiceEndpointResponseBodyData) SetEndpointType(v string) *GetServiceEndpointResponseBodyData {
	s.EndpointType = &v
	return s
}

func (s *GetServiceEndpointResponseBodyData) SetName(v string) *GetServiceEndpointResponseBodyData {
	s.Name = &v
	return s
}

func (s *GetServiceEndpointResponseBodyData) SetPublicAccessEnabled(v bool) *GetServiceEndpointResponseBodyData {
	s.PublicAccessEnabled = &v
	return s
}

func (s *GetServiceEndpointResponseBodyData) SetRegionId(v string) *GetServiceEndpointResponseBodyData {
	s.RegionId = &v
	return s
}

func (s *GetServiceEndpointResponseBodyData) SetServiceEndpointId(v string) *GetServiceEndpointResponseBodyData {
	s.ServiceEndpointId = &v
	return s
}

func (s *GetServiceEndpointResponseBodyData) SetSessionCapacity(v *GetServiceEndpointResponseBodyDataSessionCapacity) *GetServiceEndpointResponseBodyData {
	s.SessionCapacity = v
	return s
}

func (s *GetServiceEndpointResponseBodyData) SetStatus(v string) *GetServiceEndpointResponseBodyData {
	s.Status = &v
	return s
}

func (s *GetServiceEndpointResponseBodyData) SetStatusReason(v string) *GetServiceEndpointResponseBodyData {
	s.StatusReason = &v
	return s
}

func (s *GetServiceEndpointResponseBodyData) SetSupportedProtocols(v []*string) *GetServiceEndpointResponseBodyData {
	s.SupportedProtocols = v
	return s
}

func (s *GetServiceEndpointResponseBodyData) SetTarget(v *GetServiceEndpointResponseBodyDataTarget) *GetServiceEndpointResponseBodyData {
	s.Target = v
	return s
}

func (s *GetServiceEndpointResponseBodyData) SetUpdatedAt(v string) *GetServiceEndpointResponseBodyData {
	s.UpdatedAt = &v
	return s
}

func (s *GetServiceEndpointResponseBodyData) SetWorkspaceId(v string) *GetServiceEndpointResponseBodyData {
	s.WorkspaceId = &v
	return s
}

func (s *GetServiceEndpointResponseBodyData) Validate() error {
	if s.AccessUrls != nil {
		for _, item := range s.AccessUrls {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Authentication != nil {
		if err := s.Authentication.Validate(); err != nil {
			return err
		}
	}
	if s.EffectiveCapacity != nil {
		if err := s.EffectiveCapacity.Validate(); err != nil {
			return err
		}
	}
	if s.ElasticityPolicy != nil {
		if err := s.ElasticityPolicy.Validate(); err != nil {
			return err
		}
	}
	if s.SessionCapacity != nil {
		if err := s.SessionCapacity.Validate(); err != nil {
			return err
		}
	}
	if s.Target != nil {
		if err := s.Target.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetServiceEndpointResponseBodyDataAccessUrls struct {
	// The type of the access URL. Valid values: INTERNET and VPC.
	//
	// example:
	//
	// INTERNET
	AccessType *string `json:"accessType,omitempty" xml:"accessType,omitempty"`
	// The status of the access URL. Valid values: CREATING, READY, and DEGRADED.
	//
	// example:
	//
	// READY
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The reason for the access URL status. A specific reason is returned when the status is abnormal.
	//
	// example:
	//
	// ServiceEndpoint.Provider.Unavailable: no provider for the target type
	StatusReason *string `json:"statusReason,omitempty" xml:"statusReason,omitempty"`
	// The access URL.
	//
	// example:
	//
	// https://endpoint.example.com
	Url *string `json:"url,omitempty" xml:"url,omitempty"`
}

func (s GetServiceEndpointResponseBodyDataAccessUrls) String() string {
	return dara.Prettify(s)
}

func (s GetServiceEndpointResponseBodyDataAccessUrls) GoString() string {
	return s.String()
}

func (s *GetServiceEndpointResponseBodyDataAccessUrls) GetAccessType() *string {
	return s.AccessType
}

func (s *GetServiceEndpointResponseBodyDataAccessUrls) GetStatus() *string {
	return s.Status
}

func (s *GetServiceEndpointResponseBodyDataAccessUrls) GetStatusReason() *string {
	return s.StatusReason
}

func (s *GetServiceEndpointResponseBodyDataAccessUrls) GetUrl() *string {
	return s.Url
}

func (s *GetServiceEndpointResponseBodyDataAccessUrls) SetAccessType(v string) *GetServiceEndpointResponseBodyDataAccessUrls {
	s.AccessType = &v
	return s
}

func (s *GetServiceEndpointResponseBodyDataAccessUrls) SetStatus(v string) *GetServiceEndpointResponseBodyDataAccessUrls {
	s.Status = &v
	return s
}

func (s *GetServiceEndpointResponseBodyDataAccessUrls) SetStatusReason(v string) *GetServiceEndpointResponseBodyDataAccessUrls {
	s.StatusReason = &v
	return s
}

func (s *GetServiceEndpointResponseBodyDataAccessUrls) SetUrl(v string) *GetServiceEndpointResponseBodyDataAccessUrls {
	s.Url = &v
	return s
}

func (s *GetServiceEndpointResponseBodyDataAccessUrls) Validate() error {
	return dara.Validate(s)
}

type GetServiceEndpointResponseBodyDataAuthentication struct {
	// The authentication method. NONE indicates that no authentication is required. API_KEY indicates that authentication is performed by passing an API key through the x-api-key request header.
	//
	// example:
	//
	// API_KEY
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s GetServiceEndpointResponseBodyDataAuthentication) String() string {
	return dara.Prettify(s)
}

func (s GetServiceEndpointResponseBodyDataAuthentication) GoString() string {
	return s.String()
}

func (s *GetServiceEndpointResponseBodyDataAuthentication) GetType() *string {
	return s.Type
}

func (s *GetServiceEndpointResponseBodyDataAuthentication) SetType(v string) *GetServiceEndpointResponseBodyDataAuthentication {
	s.Type = &v
	return s
}

func (s *GetServiceEndpointResponseBodyDataAuthentication) Validate() error {
	return dara.Validate(s)
}

type GetServiceEndpointResponseBodyDataEffectiveCapacity struct {
	// Read-only and maps to RM autoScalingStatus.effectiveLimits.maxSandboxes. If effectiveCapacity is not null, this value must be returned in pairs with the minimum value. The value is non-negative and not less than the minimum value. 0 is a valid value. The read value is not truncated by the upper limit of 100 in the written configuration.
	//
	// example:
	//
	// 20
	MaxSandboxCount *int32 `json:"maxSandboxCount,omitempty" xml:"maxSandboxCount,omitempty"`
	// Read-only and maps to RM autoScalingStatus.effectiveLimits.minSandboxes. If effectiveCapacity is not null, this value must be returned in pairs with the maximum value. The value is non-negative and not greater than the maximum value. The read value is not truncated by the upper limit of 100 in the written configuration.
	//
	// example:
	//
	// 8
	MinSandboxCount *int32 `json:"minSandboxCount,omitempty" xml:"minSandboxCount,omitempty"`
}

func (s GetServiceEndpointResponseBodyDataEffectiveCapacity) String() string {
	return dara.Prettify(s)
}

func (s GetServiceEndpointResponseBodyDataEffectiveCapacity) GoString() string {
	return s.String()
}

func (s *GetServiceEndpointResponseBodyDataEffectiveCapacity) GetMaxSandboxCount() *int32 {
	return s.MaxSandboxCount
}

func (s *GetServiceEndpointResponseBodyDataEffectiveCapacity) GetMinSandboxCount() *int32 {
	return s.MinSandboxCount
}

func (s *GetServiceEndpointResponseBodyDataEffectiveCapacity) SetMaxSandboxCount(v int32) *GetServiceEndpointResponseBodyDataEffectiveCapacity {
	s.MaxSandboxCount = &v
	return s
}

func (s *GetServiceEndpointResponseBodyDataEffectiveCapacity) SetMinSandboxCount(v int32) *GetServiceEndpointResponseBodyDataEffectiveCapacity {
	s.MinSandboxCount = &v
	return s
}

func (s *GetServiceEndpointResponseBodyDataEffectiveCapacity) Validate() error {
	return dara.Validate(s)
}

type GetServiceEndpointResponseBodyDataElasticityPolicy struct {
	// The saved dynamic policy configuration. If the baseline configuration before release lacks dynamicPolicy, it is supplemented with enabled=false and policies=[].
	DynamicPolicy *GetServiceEndpointResponseBodyDataElasticityPolicyDynamicPolicy `json:"dynamicPolicy,omitempty" xml:"dynamicPolicy,omitempty" type:"Struct"`
	// Independent of dynamicPolicy.enabled. If omitted during an update, the original value is retained.
	//
	// example:
	//
	// true
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
	// The saved or backfilled basic maximum number of instances. The value is not less than minSandboxCount. The historical value can exceed 100, and the read value is not truncated. The basic value is used when dynamic scaling is disabled or no candidate is available.
	//
	// example:
	//
	// 5
	MaxSandboxCount *int32 `json:"maxSandboxCount,omitempty" xml:"maxSandboxCount,omitempty"`
	// The saved target value. The historical default value is backfilled as 0, and the original value is retained when switching to timed scheduling.
	//
	// example:
	//
	// 2
	MinIdleSessions *int32 `json:"minIdleSessions,omitempty" xml:"minIdleSessions,omitempty"`
	// The saved or backfilled basic minimum number of instances. The value is non-negative and not greater than maxSandboxCount. The historical value can exceed 100, and the read value is not truncated. A newly written complete configuration must still meet the 0 to 100 range.
	//
	// example:
	//
	// 1
	MinSandboxCount *int32 `json:"minSandboxCount,omitempty" xml:"minSandboxCount,omitempty"`
	// SESSION_WATERLINE supplements the capacity based on the number of idle sessions. SCHEDULED schedules based on timed rules. Old requests are derived based on the dynamicPolicy switch and non-null rules.
	//
	// example:
	//
	// SESSION_WATERLINE
	ScalingMode *string `json:"scalingMode,omitempty" xml:"scalingMode,omitempty"`
}

func (s GetServiceEndpointResponseBodyDataElasticityPolicy) String() string {
	return dara.Prettify(s)
}

func (s GetServiceEndpointResponseBodyDataElasticityPolicy) GoString() string {
	return s.String()
}

func (s *GetServiceEndpointResponseBodyDataElasticityPolicy) GetDynamicPolicy() *GetServiceEndpointResponseBodyDataElasticityPolicyDynamicPolicy {
	return s.DynamicPolicy
}

func (s *GetServiceEndpointResponseBodyDataElasticityPolicy) GetEnabled() *bool {
	return s.Enabled
}

func (s *GetServiceEndpointResponseBodyDataElasticityPolicy) GetMaxSandboxCount() *int32 {
	return s.MaxSandboxCount
}

func (s *GetServiceEndpointResponseBodyDataElasticityPolicy) GetMinIdleSessions() *int32 {
	return s.MinIdleSessions
}

func (s *GetServiceEndpointResponseBodyDataElasticityPolicy) GetMinSandboxCount() *int32 {
	return s.MinSandboxCount
}

func (s *GetServiceEndpointResponseBodyDataElasticityPolicy) GetScalingMode() *string {
	return s.ScalingMode
}

func (s *GetServiceEndpointResponseBodyDataElasticityPolicy) SetDynamicPolicy(v *GetServiceEndpointResponseBodyDataElasticityPolicyDynamicPolicy) *GetServiceEndpointResponseBodyDataElasticityPolicy {
	s.DynamicPolicy = v
	return s
}

func (s *GetServiceEndpointResponseBodyDataElasticityPolicy) SetEnabled(v bool) *GetServiceEndpointResponseBodyDataElasticityPolicy {
	s.Enabled = &v
	return s
}

func (s *GetServiceEndpointResponseBodyDataElasticityPolicy) SetMaxSandboxCount(v int32) *GetServiceEndpointResponseBodyDataElasticityPolicy {
	s.MaxSandboxCount = &v
	return s
}

func (s *GetServiceEndpointResponseBodyDataElasticityPolicy) SetMinIdleSessions(v int32) *GetServiceEndpointResponseBodyDataElasticityPolicy {
	s.MinIdleSessions = &v
	return s
}

func (s *GetServiceEndpointResponseBodyDataElasticityPolicy) SetMinSandboxCount(v int32) *GetServiceEndpointResponseBodyDataElasticityPolicy {
	s.MinSandboxCount = &v
	return s
}

func (s *GetServiceEndpointResponseBodyDataElasticityPolicy) SetScalingMode(v string) *GetServiceEndpointResponseBodyDataElasticityPolicy {
	s.ScalingMode = &v
	return s
}

func (s *GetServiceEndpointResponseBodyDataElasticityPolicy) Validate() error {
	if s.DynamicPolicy != nil {
		if err := s.DynamicPolicy.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetServiceEndpointResponseBodyDataElasticityPolicyDynamicPolicy struct {
	// Specifies whether to enable dynamic policies. This parameter is required when you create a resource. If you omit this parameter during an update, the original value is retained. If you disable this feature, existing policies are retained and the baseline upper and lower limits are restored. If you re-enable this feature, calculations are performed immediately. When this feature is ultimately enabled, policies cannot be empty.
	//
	// example:
	//
	// true
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
	// The complete list of dynamic policies. This parameter is required when you create a resource. If you omit this parameter during an update, the original list is retained. If you pass this parameter, the entire list is replaced instead of being merged by ID. To clear the list, you must also ensure that enabled is ultimately set to false. Each item must be complete. Required conditions and cross-field constraints are validated by the server. The display order does not indicate priority.
	Policies []*GetServiceEndpointResponseBodyDataElasticityPolicyDynamicPolicyPolicies `json:"policies,omitempty" xml:"policies,omitempty" type:"Repeated"`
}

func (s GetServiceEndpointResponseBodyDataElasticityPolicyDynamicPolicy) String() string {
	return dara.Prettify(s)
}

func (s GetServiceEndpointResponseBodyDataElasticityPolicyDynamicPolicy) GoString() string {
	return s.String()
}

func (s *GetServiceEndpointResponseBodyDataElasticityPolicyDynamicPolicy) GetEnabled() *bool {
	return s.Enabled
}

func (s *GetServiceEndpointResponseBodyDataElasticityPolicyDynamicPolicy) GetPolicies() []*GetServiceEndpointResponseBodyDataElasticityPolicyDynamicPolicyPolicies {
	return s.Policies
}

func (s *GetServiceEndpointResponseBodyDataElasticityPolicyDynamicPolicy) SetEnabled(v bool) *GetServiceEndpointResponseBodyDataElasticityPolicyDynamicPolicy {
	s.Enabled = &v
	return s
}

func (s *GetServiceEndpointResponseBodyDataElasticityPolicyDynamicPolicy) SetPolicies(v []*GetServiceEndpointResponseBodyDataElasticityPolicyDynamicPolicyPolicies) *GetServiceEndpointResponseBodyDataElasticityPolicyDynamicPolicy {
	s.Policies = v
	return s
}

func (s *GetServiceEndpointResponseBodyDataElasticityPolicyDynamicPolicy) Validate() error {
	if s.Policies != nil {
		for _, item := range s.Policies {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetServiceEndpointResponseBodyDataElasticityPolicyDynamicPolicyPolicies struct {
	// The end time of the validity period. This parameter is required only when validity is set to range. The format is the same as startTime, the seconds are fixed at 00, and the value must be later than startTime. The interval does not include the end time. If validity is set to forever, the start and end times must be omitted. Valid dates and cross-field constraints are validated by the console.
	//
	// example:
	//
	// 2026-12-01T00:00:00
	EndTime *string `json:"endTime,omitempty" xml:"endTime,omitempty"`
	// The policy identifier. This parameter is required and must be unique and stable within the endpoint. It is generated by the frontend when a policy is added, and is retained during editing and retries.
	//
	// example:
	//
	// policy-weekday
	Id *string `json:"id,omitempty" xml:"id,omitempty"`
	// The priority of the policy. This parameter is required. A value of 5 indicates normal priority, and 10 indicates high priority. When you add a policy, the default selection is normal priority. You must explicitly provide this parameter upon submission, and no default value is set by the API. When dynamicPolicy.enabled is ultimately set to true, the validity periods of high-priority policies cannot overlap, except for end-to-end connections. Long-term high-priority policies can overlap with other high-priority policies. When the feature is disabled, overlapping drafts can be saved, and the final configuration is validated when the feature is re-enabled. The validity of other fields and trigger conflicts within the policy are always validated. The priority parameter must be explicitly provided.
	//
	// example:
	//
	// 5
	Priority *int32 `json:"priority,omitempty" xml:"priority,omitempty"`
	// The recurrence cycle. This parameter is required. A value of daily indicates every day, weekly indicates every week, and monthly indicates every month. Only submit fields that correspond to the specified cycle.
	//
	// example:
	//
	// weekly
	Repeat *string `json:"repeat,omitempty" xml:"repeat,omitempty"`
	// The start time of the validity period. This parameter is required only when validity is set to range. The value must be in the YYYY-MM-DDTHH:mm:ss format in the policy time zone, without a time zone offset. The seconds are fixed at 00. The interval includes the start time. When you edit the policy, existing past start times are retained, and updates or retries are not rejected simply because the start time is earlier than the current time.
	//
	// example:
	//
	// 2026-11-01T00:00:00
	StartTime *string `json:"startTime,omitempty" xml:"startTime,omitempty"`
	// The periodic trigger time points. This parameter is required and cannot be empty. Each item must be complete. The days of the week or days of the month are configured independently for each item. Within the same policy, daily triggers conflict if they have the same time. Weekly and monthly triggers conflict only if they have the same time and intersecting date sets. This is validated by the console.
	TimePoints []*GetServiceEndpointResponseBodyDataElasticityPolicyDynamicPolicyPoliciesTimePoints `json:"timePoints,omitempty" xml:"timePoints,omitempty" type:"Repeated"`
	// The time zone of the policy. This parameter is required and must be a valid IANA time zone. All dates and times in this policy are interpreted in this time zone.
	//
	// example:
	//
	// Asia/Shanghai
	TimeZone *string `json:"timeZone,omitempty" xml:"timeZone,omitempty"`
	// The validity period type of the policy. This parameter is required. A value of forever indicates long-term validity, and range indicates short-term validity. After expiration, the policy and its trigger results exit the current calculation, and the remaining policies are recalculated. If no candidates are available, the baseline values are restored. Saved configurations are not automatically deleted.
	//
	// example:
	//
	// range
	Validity *string `json:"validity,omitempty" xml:"validity,omitempty"`
}

func (s GetServiceEndpointResponseBodyDataElasticityPolicyDynamicPolicyPolicies) String() string {
	return dara.Prettify(s)
}

func (s GetServiceEndpointResponseBodyDataElasticityPolicyDynamicPolicyPolicies) GoString() string {
	return s.String()
}

func (s *GetServiceEndpointResponseBodyDataElasticityPolicyDynamicPolicyPolicies) GetEndTime() *string {
	return s.EndTime
}

func (s *GetServiceEndpointResponseBodyDataElasticityPolicyDynamicPolicyPolicies) GetId() *string {
	return s.Id
}

func (s *GetServiceEndpointResponseBodyDataElasticityPolicyDynamicPolicyPolicies) GetPriority() *int32 {
	return s.Priority
}

func (s *GetServiceEndpointResponseBodyDataElasticityPolicyDynamicPolicyPolicies) GetRepeat() *string {
	return s.Repeat
}

func (s *GetServiceEndpointResponseBodyDataElasticityPolicyDynamicPolicyPolicies) GetStartTime() *string {
	return s.StartTime
}

func (s *GetServiceEndpointResponseBodyDataElasticityPolicyDynamicPolicyPolicies) GetTimePoints() []*GetServiceEndpointResponseBodyDataElasticityPolicyDynamicPolicyPoliciesTimePoints {
	return s.TimePoints
}

func (s *GetServiceEndpointResponseBodyDataElasticityPolicyDynamicPolicyPolicies) GetTimeZone() *string {
	return s.TimeZone
}

func (s *GetServiceEndpointResponseBodyDataElasticityPolicyDynamicPolicyPolicies) GetValidity() *string {
	return s.Validity
}

func (s *GetServiceEndpointResponseBodyDataElasticityPolicyDynamicPolicyPolicies) SetEndTime(v string) *GetServiceEndpointResponseBodyDataElasticityPolicyDynamicPolicyPolicies {
	s.EndTime = &v
	return s
}

func (s *GetServiceEndpointResponseBodyDataElasticityPolicyDynamicPolicyPolicies) SetId(v string) *GetServiceEndpointResponseBodyDataElasticityPolicyDynamicPolicyPolicies {
	s.Id = &v
	return s
}

func (s *GetServiceEndpointResponseBodyDataElasticityPolicyDynamicPolicyPolicies) SetPriority(v int32) *GetServiceEndpointResponseBodyDataElasticityPolicyDynamicPolicyPolicies {
	s.Priority = &v
	return s
}

func (s *GetServiceEndpointResponseBodyDataElasticityPolicyDynamicPolicyPolicies) SetRepeat(v string) *GetServiceEndpointResponseBodyDataElasticityPolicyDynamicPolicyPolicies {
	s.Repeat = &v
	return s
}

func (s *GetServiceEndpointResponseBodyDataElasticityPolicyDynamicPolicyPolicies) SetStartTime(v string) *GetServiceEndpointResponseBodyDataElasticityPolicyDynamicPolicyPolicies {
	s.StartTime = &v
	return s
}

func (s *GetServiceEndpointResponseBodyDataElasticityPolicyDynamicPolicyPolicies) SetTimePoints(v []*GetServiceEndpointResponseBodyDataElasticityPolicyDynamicPolicyPoliciesTimePoints) *GetServiceEndpointResponseBodyDataElasticityPolicyDynamicPolicyPolicies {
	s.TimePoints = v
	return s
}

func (s *GetServiceEndpointResponseBodyDataElasticityPolicyDynamicPolicyPolicies) SetTimeZone(v string) *GetServiceEndpointResponseBodyDataElasticityPolicyDynamicPolicyPolicies {
	s.TimeZone = &v
	return s
}

func (s *GetServiceEndpointResponseBodyDataElasticityPolicyDynamicPolicyPolicies) SetValidity(v string) *GetServiceEndpointResponseBodyDataElasticityPolicyDynamicPolicyPolicies {
	s.Validity = &v
	return s
}

func (s *GetServiceEndpointResponseBodyDataElasticityPolicyDynamicPolicyPolicies) Validate() error {
	if s.TimePoints != nil {
		for _, item := range s.TimePoints {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetServiceEndpointResponseBodyDataElasticityPolicyDynamicPolicyPoliciesTimePoints struct {
	// The target maximum number of instances. This parameter is required. Valid values are integers from 1 to 100.
	//
	// example:
	//
	// 5
	MaxInstances *int32 `json:"maxInstances,omitempty" xml:"maxInstances,omitempty"`
	// The target minimum number of instances. This parameter is required. Valid values are integers from 0 to 100. The value cannot be greater than the maxInstances value of the same item.
	//
	// example:
	//
	// 1
	MinInstances *int32 `json:"minInstances,omitempty" xml:"minInstances,omitempty"`
	// The days of the month. This parameter is required only for each trigger point of a monthly cycle. It cannot be empty and must contain unique values. Valid values are integers from 1 to 31. Each row is selected independently. Triggers do not occur on dates that do not exist in a specific month, and they are not postponed to the end of the month. This parameter must be omitted for other cycles.
	MonthDays []*int32 `json:"monthDays,omitempty" xml:"monthDays,omitempty" type:"Repeated"`
	// The trigger time. This parameter is required and must be in the HH:mm:ss format. It is interpreted in the time zone of the associated policy. The time is accurate to the minute, and the seconds are fixed at 00.
	//
	// example:
	//
	// 09:00:00
	Time *string `json:"time,omitempty" xml:"time,omitempty"`
	// The days of the week. This parameter is required only for each trigger point of a weekly cycle. It cannot be empty and must contain unique values. Valid values are integers from 1 to 7, where 1 indicates Monday and 7 indicates Sunday. Each row is selected independently. This parameter must be omitted for other cycles.
	Weekdays []*int32 `json:"weekdays,omitempty" xml:"weekdays,omitempty" type:"Repeated"`
}

func (s GetServiceEndpointResponseBodyDataElasticityPolicyDynamicPolicyPoliciesTimePoints) String() string {
	return dara.Prettify(s)
}

func (s GetServiceEndpointResponseBodyDataElasticityPolicyDynamicPolicyPoliciesTimePoints) GoString() string {
	return s.String()
}

func (s *GetServiceEndpointResponseBodyDataElasticityPolicyDynamicPolicyPoliciesTimePoints) GetMaxInstances() *int32 {
	return s.MaxInstances
}

func (s *GetServiceEndpointResponseBodyDataElasticityPolicyDynamicPolicyPoliciesTimePoints) GetMinInstances() *int32 {
	return s.MinInstances
}

func (s *GetServiceEndpointResponseBodyDataElasticityPolicyDynamicPolicyPoliciesTimePoints) GetMonthDays() []*int32 {
	return s.MonthDays
}

func (s *GetServiceEndpointResponseBodyDataElasticityPolicyDynamicPolicyPoliciesTimePoints) GetTime() *string {
	return s.Time
}

func (s *GetServiceEndpointResponseBodyDataElasticityPolicyDynamicPolicyPoliciesTimePoints) GetWeekdays() []*int32 {
	return s.Weekdays
}

func (s *GetServiceEndpointResponseBodyDataElasticityPolicyDynamicPolicyPoliciesTimePoints) SetMaxInstances(v int32) *GetServiceEndpointResponseBodyDataElasticityPolicyDynamicPolicyPoliciesTimePoints {
	s.MaxInstances = &v
	return s
}

func (s *GetServiceEndpointResponseBodyDataElasticityPolicyDynamicPolicyPoliciesTimePoints) SetMinInstances(v int32) *GetServiceEndpointResponseBodyDataElasticityPolicyDynamicPolicyPoliciesTimePoints {
	s.MinInstances = &v
	return s
}

func (s *GetServiceEndpointResponseBodyDataElasticityPolicyDynamicPolicyPoliciesTimePoints) SetMonthDays(v []*int32) *GetServiceEndpointResponseBodyDataElasticityPolicyDynamicPolicyPoliciesTimePoints {
	s.MonthDays = v
	return s
}

func (s *GetServiceEndpointResponseBodyDataElasticityPolicyDynamicPolicyPoliciesTimePoints) SetTime(v string) *GetServiceEndpointResponseBodyDataElasticityPolicyDynamicPolicyPoliciesTimePoints {
	s.Time = &v
	return s
}

func (s *GetServiceEndpointResponseBodyDataElasticityPolicyDynamicPolicyPoliciesTimePoints) SetWeekdays(v []*int32) *GetServiceEndpointResponseBodyDataElasticityPolicyDynamicPolicyPoliciesTimePoints {
	s.Weekdays = v
	return s
}

func (s *GetServiceEndpointResponseBodyDataElasticityPolicyDynamicPolicyPoliciesTimePoints) Validate() error {
	return dara.Validate(s)
}

type GetServiceEndpointResponseBodyDataSessionCapacity struct {
	// Obtained from RM autoScalingStatus.countedSandboxes and used for the waterline page.
	//
	// if can be null:
	// true
	//
	// example:
	//
	// 2
	CurrentInstances *int32 `json:"currentInstances,omitempty" xml:"currentInstances,omitempty"`
	// Obtained from the total number of idle slots in the runtime environment corresponding to this endpoint and the waterline target. The value is null if the RM has not provided the data or the statistical range cannot be matched.
	//
	// if can be null:
	// true
	//
	// example:
	//
	// 3
	IdleSessionSlots *int64 `json:"idleSessionSlots,omitempty" xml:"idleSessionSlots,omitempty"`
	// Obtained from the sum of PENDING and RESUMING in RM sandboxPhaseCounts. If a phase is missing when phase statistics are obtained, it is counted as 0.
	//
	// if can be null:
	// true
	//
	// example:
	//
	// 1
	ProvisioningInstances *int32 `json:"provisioningInstances,omitempty" xml:"provisioningInstances,omitempty"`
	// Obtained from RM autoScalingStatus.readySandboxes.
	//
	// if can be null:
	// true
	//
	// example:
	//
	// 1
	ReadyInstances *int32 `json:"readyInstances,omitempty" xml:"readyInstances,omitempty"`
}

func (s GetServiceEndpointResponseBodyDataSessionCapacity) String() string {
	return dara.Prettify(s)
}

func (s GetServiceEndpointResponseBodyDataSessionCapacity) GoString() string {
	return s.String()
}

func (s *GetServiceEndpointResponseBodyDataSessionCapacity) GetCurrentInstances() *int32 {
	return s.CurrentInstances
}

func (s *GetServiceEndpointResponseBodyDataSessionCapacity) GetIdleSessionSlots() *int64 {
	return s.IdleSessionSlots
}

func (s *GetServiceEndpointResponseBodyDataSessionCapacity) GetProvisioningInstances() *int32 {
	return s.ProvisioningInstances
}

func (s *GetServiceEndpointResponseBodyDataSessionCapacity) GetReadyInstances() *int32 {
	return s.ReadyInstances
}

func (s *GetServiceEndpointResponseBodyDataSessionCapacity) SetCurrentInstances(v int32) *GetServiceEndpointResponseBodyDataSessionCapacity {
	s.CurrentInstances = &v
	return s
}

func (s *GetServiceEndpointResponseBodyDataSessionCapacity) SetIdleSessionSlots(v int64) *GetServiceEndpointResponseBodyDataSessionCapacity {
	s.IdleSessionSlots = &v
	return s
}

func (s *GetServiceEndpointResponseBodyDataSessionCapacity) SetProvisioningInstances(v int32) *GetServiceEndpointResponseBodyDataSessionCapacity {
	s.ProvisioningInstances = &v
	return s
}

func (s *GetServiceEndpointResponseBodyDataSessionCapacity) SetReadyInstances(v int32) *GetServiceEndpointResponseBodyDataSessionCapacity {
	s.ReadyInstances = &v
	return s
}

func (s *GetServiceEndpointResponseBodyDataSessionCapacity) Validate() error {
	return dara.Validate(s)
}

type GetServiceEndpointResponseBodyDataTarget struct {
	// The ID of the target agent. This parameter is returned when the target type is AGENT_VERSION.
	//
	// example:
	//
	// agent-123456
	AgentId *string `json:"agentId,omitempty" xml:"agentId,omitempty"`
	// The version number of the target agent. This parameter is returned when the target type is AGENT_VERSION.
	//
	// example:
	//
	// v1
	AgentVersion *string `json:"agentVersion,omitempty" xml:"agentVersion,omitempty"`
	// The type of the collaboration component. This parameter is returned when the target type is TEAM_COLLABORATION.
	//
	// example:
	//
	// ELEMENT_WEB
	CollaborationComponent *string `json:"collaborationComponent,omitempty" xml:"collaborationComponent,omitempty"`
	// The ID of the workspace resource binding associated with the target collaboration component. This parameter is returned when the target type is TEAM_COLLABORATION.
	//
	// example:
	//
	// wrb-123456
	ResourceBindingId *string `json:"resourceBindingId,omitempty" xml:"resourceBindingId,omitempty"`
	// The target type. Valid values: AGENT_VERSION and TEAM_COLLABORATION.
	//
	// example:
	//
	// AGENT_VERSION
	TargetType *string `json:"targetType,omitempty" xml:"targetType,omitempty"`
}

func (s GetServiceEndpointResponseBodyDataTarget) String() string {
	return dara.Prettify(s)
}

func (s GetServiceEndpointResponseBodyDataTarget) GoString() string {
	return s.String()
}

func (s *GetServiceEndpointResponseBodyDataTarget) GetAgentId() *string {
	return s.AgentId
}

func (s *GetServiceEndpointResponseBodyDataTarget) GetAgentVersion() *string {
	return s.AgentVersion
}

func (s *GetServiceEndpointResponseBodyDataTarget) GetCollaborationComponent() *string {
	return s.CollaborationComponent
}

func (s *GetServiceEndpointResponseBodyDataTarget) GetResourceBindingId() *string {
	return s.ResourceBindingId
}

func (s *GetServiceEndpointResponseBodyDataTarget) GetTargetType() *string {
	return s.TargetType
}

func (s *GetServiceEndpointResponseBodyDataTarget) SetAgentId(v string) *GetServiceEndpointResponseBodyDataTarget {
	s.AgentId = &v
	return s
}

func (s *GetServiceEndpointResponseBodyDataTarget) SetAgentVersion(v string) *GetServiceEndpointResponseBodyDataTarget {
	s.AgentVersion = &v
	return s
}

func (s *GetServiceEndpointResponseBodyDataTarget) SetCollaborationComponent(v string) *GetServiceEndpointResponseBodyDataTarget {
	s.CollaborationComponent = &v
	return s
}

func (s *GetServiceEndpointResponseBodyDataTarget) SetResourceBindingId(v string) *GetServiceEndpointResponseBodyDataTarget {
	s.ResourceBindingId = &v
	return s
}

func (s *GetServiceEndpointResponseBodyDataTarget) SetTargetType(v string) *GetServiceEndpointResponseBodyDataTarget {
	s.TargetType = &v
	return s
}

func (s *GetServiceEndpointResponseBodyDataTarget) Validate() error {
	return dara.Validate(s)
}

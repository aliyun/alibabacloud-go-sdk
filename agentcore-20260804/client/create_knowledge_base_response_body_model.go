// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateKnowledgeBaseResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *CreateKnowledgeBaseResponseBody
	GetCode() *string
	SetData(v *CreateKnowledgeBaseResponseBodyData) *CreateKnowledgeBaseResponseBody
	GetData() *CreateKnowledgeBaseResponseBodyData
	SetHttpStatusCode(v int32) *CreateKnowledgeBaseResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *CreateKnowledgeBaseResponseBody
	GetMessage() *string
	SetRequestId(v string) *CreateKnowledgeBaseResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *CreateKnowledgeBaseResponseBody
	GetSuccess() *bool
}

type CreateKnowledgeBaseResponseBody struct {
	// The stable result code.
	//
	// example:
	//
	// SUCCESS
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The details of the knowledge base that has entered the creation process, including the tenant ownership, status, and lastError. You can call the GetKnowledgeBase or ListKnowledgeBases operation to query the creation result.
	Data *CreateKnowledgeBaseResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The actual HTTP status code.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"httpStatusCode,omitempty" xml:"httpStatusCode,omitempty"`
	// The description of the data masking result.
	//
	// example:
	//
	// success
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// The request tracking ID.
	//
	// example:
	//
	// 01A00000-0000-0000-0000-000000000001
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// Indicates whether the request is successful.
	Success *bool `json:"success,omitempty" xml:"success,omitempty"`
}

func (s CreateKnowledgeBaseResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateKnowledgeBaseResponseBody) GoString() string {
	return s.String()
}

func (s *CreateKnowledgeBaseResponseBody) GetCode() *string {
	return s.Code
}

func (s *CreateKnowledgeBaseResponseBody) GetData() *CreateKnowledgeBaseResponseBodyData {
	return s.Data
}

func (s *CreateKnowledgeBaseResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *CreateKnowledgeBaseResponseBody) GetMessage() *string {
	return s.Message
}

func (s *CreateKnowledgeBaseResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateKnowledgeBaseResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *CreateKnowledgeBaseResponseBody) SetCode(v string) *CreateKnowledgeBaseResponseBody {
	s.Code = &v
	return s
}

func (s *CreateKnowledgeBaseResponseBody) SetData(v *CreateKnowledgeBaseResponseBodyData) *CreateKnowledgeBaseResponseBody {
	s.Data = v
	return s
}

func (s *CreateKnowledgeBaseResponseBody) SetHttpStatusCode(v int32) *CreateKnowledgeBaseResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *CreateKnowledgeBaseResponseBody) SetMessage(v string) *CreateKnowledgeBaseResponseBody {
	s.Message = &v
	return s
}

func (s *CreateKnowledgeBaseResponseBody) SetRequestId(v string) *CreateKnowledgeBaseResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateKnowledgeBaseResponseBody) SetSuccess(v bool) *CreateKnowledgeBaseResponseBody {
	s.Success = &v
	return s
}

func (s *CreateKnowledgeBaseResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateKnowledgeBaseResponseBodyData struct {
	// Specifies whether asset tags can be set and filtered by using the tags parameter of SearchKnowledgeBase.
	//
	// example:
	//
	// true
	AssetTagsEnabled *bool `json:"assetTagsEnabled,omitempty" xml:"assetTagsEnabled,omitempty"`
	// Deprecated
	//
	// The default text chunking configuration. This is the effective configuration with parsed default values, which only affects subsequently newly uploaded or explicitly reprocessed assets.
	ChunkConfiguration *CreateKnowledgeBaseResponseBodyDataChunkConfiguration `json:"chunkConfiguration,omitempty" xml:"chunkConfiguration,omitempty" type:"Struct"`
	// The configuration mode selected during creation. AUTO indicates intelligent configuration, and CUSTOM indicates custom configuration. The configuration mode cannot be changed after creation.
	//
	// example:
	//
	// AUTO
	ConfigurationMode *string `json:"configurationMode,omitempty" xml:"configurationMode,omitempty"`
	// The time in ISO 8601 UTC format.
	//
	// example:
	//
	// 2026-10-27T02:00:00Z
	CreatedAt *string `json:"createdAt,omitempty" xml:"createdAt,omitempty"`
	// The description.
	//
	// if can be null:
	// true
	//
	// example:
	//
	// Product documentation
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// Deprecated
	//
	// The vector dimensions that actually take effect. Default value: 1024. It cannot be modified after creation.
	//
	// example:
	//
	// 1024
	EmbeddingDimension *int32 `json:"embeddingDimension,omitempty" xml:"embeddingDimension,omitempty"`
	// Deprecated
	//
	// The name of the model that actually takes effect. It cannot be modified after creation. Default value: text-embedding-v4.
	//
	// example:
	//
	// text-embedding-v4
	EmbeddingModel *string `json:"embeddingModel,omitempty" xml:"embeddingModel,omitempty"`
	// The encryption configuration of the knowledge base. To query the real-time key usage status, call GetKnowledgeBase.
	Encryption *CreateKnowledgeBaseResponseBodyDataEncryption `json:"encryption,omitempty" xml:"encryption,omitempty" type:"Struct"`
	// The stable knowledge base ID generated by the platform. It is persistently bound to the tenantId and workspaceId. Queries and modifications must verify all three identifiers simultaneously. Access based solely on the ID is not allowed.
	//
	// example:
	//
	// kb-001
	KnowledgeBaseId *string `json:"knowledgeBaseId,omitempty" xml:"knowledgeBaseId,omitempty"`
	// The desensitized error summary returned when a lifecycle operation fails.
	//
	// if can be null:
	// true
	LastError *CreateKnowledgeBaseResponseBodyDataLastError `json:"lastError,omitempty" xml:"lastError,omitempty" type:"Struct"`
	// The metadata schema. It is determined upon creation and cannot be modified afterward. It contains configurations for constants or system variables.
	MetadataSchema []*CreateKnowledgeBaseResponseBodyDataMetadataSchema `json:"metadataSchema,omitempty" xml:"metadataSchema,omitempty" type:"Repeated"`
	// In intelligent mode, only the assetTypes of the file types that are actually allowed to be uploaded are returned. In custom mode, the text configuration is returned through multimodal.text, and the enabled image and video configurations are returned. When you create a multimodal knowledge base, if you pass any of embeddingModel, embeddingDimension, or chunkConfiguration at the top level, the response also returns these three items at the top level. Updates do not change the return location.
	Multimodal *CreateKnowledgeBaseResponseBodyDataMultimodal `json:"multimodal,omitempty" xml:"multimodal,omitempty" type:"Struct"`
	// The display name of the knowledge base.
	//
	// example:
	//
	// product-docs
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The region where the knowledge base is located. It is the same as the region of the associated workspace and is maintained by the server.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"regionId,omitempty" xml:"regionId,omitempty"`
	// The effective search configuration with parsed platform defaults. This configuration can be overridden by a single search request.
	SearchConfiguration *CreateKnowledgeBaseResponseBodyDataSearchConfiguration `json:"searchConfiguration,omitempty" xml:"searchConfiguration,omitempty" type:"Struct"`
	// You can call the GetKnowledgeBase and ListKnowledgeBases operations to query the creation progress. Creating indicates that the knowledge base is being created. Active indicates that the knowledge base is created. CreateFailed indicates that the creation failed. The response to a deletion request may return Deleting, DeleteFailed, or Deleted. After a deletion request is accepted, GetKnowledgeBase returns that the resource does not exist, ListKnowledgeBases no longer displays the resource, and the system continues to clean up the resource in the background. For the cause of a creation failure, see lastError.
	//
	// example:
	//
	// Active
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The read-only tenant ownership. It is resolved by Magic based on the trusted gateway call identity and bound during creation. It is consistent with the tenant of the workspace to which the knowledge base belongs. Client-specified or modified values are not accepted.
	//
	// example:
	//
	// 1234567890123456
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
	// The time in ISO 8601 UTC format.
	//
	// example:
	//
	// 2026-10-27T02:05:00Z
	UpdatedAt *string `json:"updatedAt,omitempty" xml:"updatedAt,omitempty"`
	// The AgentCore workspace to which the resource belongs.
	//
	// example:
	//
	// ws-001
	WorkspaceId *string `json:"workspaceId,omitempty" xml:"workspaceId,omitempty"`
}

func (s CreateKnowledgeBaseResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s CreateKnowledgeBaseResponseBodyData) GoString() string {
	return s.String()
}

func (s *CreateKnowledgeBaseResponseBodyData) GetAssetTagsEnabled() *bool {
	return s.AssetTagsEnabled
}

func (s *CreateKnowledgeBaseResponseBodyData) GetChunkConfiguration() *CreateKnowledgeBaseResponseBodyDataChunkConfiguration {
	return s.ChunkConfiguration
}

func (s *CreateKnowledgeBaseResponseBodyData) GetConfigurationMode() *string {
	return s.ConfigurationMode
}

func (s *CreateKnowledgeBaseResponseBodyData) GetCreatedAt() *string {
	return s.CreatedAt
}

func (s *CreateKnowledgeBaseResponseBodyData) GetDescription() *string {
	return s.Description
}

func (s *CreateKnowledgeBaseResponseBodyData) GetEmbeddingDimension() *int32 {
	return s.EmbeddingDimension
}

func (s *CreateKnowledgeBaseResponseBodyData) GetEmbeddingModel() *string {
	return s.EmbeddingModel
}

func (s *CreateKnowledgeBaseResponseBodyData) GetEncryption() *CreateKnowledgeBaseResponseBodyDataEncryption {
	return s.Encryption
}

func (s *CreateKnowledgeBaseResponseBodyData) GetKnowledgeBaseId() *string {
	return s.KnowledgeBaseId
}

func (s *CreateKnowledgeBaseResponseBodyData) GetLastError() *CreateKnowledgeBaseResponseBodyDataLastError {
	return s.LastError
}

func (s *CreateKnowledgeBaseResponseBodyData) GetMetadataSchema() []*CreateKnowledgeBaseResponseBodyDataMetadataSchema {
	return s.MetadataSchema
}

func (s *CreateKnowledgeBaseResponseBodyData) GetMultimodal() *CreateKnowledgeBaseResponseBodyDataMultimodal {
	return s.Multimodal
}

func (s *CreateKnowledgeBaseResponseBodyData) GetName() *string {
	return s.Name
}

func (s *CreateKnowledgeBaseResponseBodyData) GetRegionId() *string {
	return s.RegionId
}

func (s *CreateKnowledgeBaseResponseBodyData) GetSearchConfiguration() *CreateKnowledgeBaseResponseBodyDataSearchConfiguration {
	return s.SearchConfiguration
}

func (s *CreateKnowledgeBaseResponseBodyData) GetStatus() *string {
	return s.Status
}

func (s *CreateKnowledgeBaseResponseBodyData) GetTenantId() *string {
	return s.TenantId
}

func (s *CreateKnowledgeBaseResponseBodyData) GetUpdatedAt() *string {
	return s.UpdatedAt
}

func (s *CreateKnowledgeBaseResponseBodyData) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *CreateKnowledgeBaseResponseBodyData) SetAssetTagsEnabled(v bool) *CreateKnowledgeBaseResponseBodyData {
	s.AssetTagsEnabled = &v
	return s
}

func (s *CreateKnowledgeBaseResponseBodyData) SetChunkConfiguration(v *CreateKnowledgeBaseResponseBodyDataChunkConfiguration) *CreateKnowledgeBaseResponseBodyData {
	s.ChunkConfiguration = v
	return s
}

func (s *CreateKnowledgeBaseResponseBodyData) SetConfigurationMode(v string) *CreateKnowledgeBaseResponseBodyData {
	s.ConfigurationMode = &v
	return s
}

func (s *CreateKnowledgeBaseResponseBodyData) SetCreatedAt(v string) *CreateKnowledgeBaseResponseBodyData {
	s.CreatedAt = &v
	return s
}

func (s *CreateKnowledgeBaseResponseBodyData) SetDescription(v string) *CreateKnowledgeBaseResponseBodyData {
	s.Description = &v
	return s
}

func (s *CreateKnowledgeBaseResponseBodyData) SetEmbeddingDimension(v int32) *CreateKnowledgeBaseResponseBodyData {
	s.EmbeddingDimension = &v
	return s
}

func (s *CreateKnowledgeBaseResponseBodyData) SetEmbeddingModel(v string) *CreateKnowledgeBaseResponseBodyData {
	s.EmbeddingModel = &v
	return s
}

func (s *CreateKnowledgeBaseResponseBodyData) SetEncryption(v *CreateKnowledgeBaseResponseBodyDataEncryption) *CreateKnowledgeBaseResponseBodyData {
	s.Encryption = v
	return s
}

func (s *CreateKnowledgeBaseResponseBodyData) SetKnowledgeBaseId(v string) *CreateKnowledgeBaseResponseBodyData {
	s.KnowledgeBaseId = &v
	return s
}

func (s *CreateKnowledgeBaseResponseBodyData) SetLastError(v *CreateKnowledgeBaseResponseBodyDataLastError) *CreateKnowledgeBaseResponseBodyData {
	s.LastError = v
	return s
}

func (s *CreateKnowledgeBaseResponseBodyData) SetMetadataSchema(v []*CreateKnowledgeBaseResponseBodyDataMetadataSchema) *CreateKnowledgeBaseResponseBodyData {
	s.MetadataSchema = v
	return s
}

func (s *CreateKnowledgeBaseResponseBodyData) SetMultimodal(v *CreateKnowledgeBaseResponseBodyDataMultimodal) *CreateKnowledgeBaseResponseBodyData {
	s.Multimodal = v
	return s
}

func (s *CreateKnowledgeBaseResponseBodyData) SetName(v string) *CreateKnowledgeBaseResponseBodyData {
	s.Name = &v
	return s
}

func (s *CreateKnowledgeBaseResponseBodyData) SetRegionId(v string) *CreateKnowledgeBaseResponseBodyData {
	s.RegionId = &v
	return s
}

func (s *CreateKnowledgeBaseResponseBodyData) SetSearchConfiguration(v *CreateKnowledgeBaseResponseBodyDataSearchConfiguration) *CreateKnowledgeBaseResponseBodyData {
	s.SearchConfiguration = v
	return s
}

func (s *CreateKnowledgeBaseResponseBodyData) SetStatus(v string) *CreateKnowledgeBaseResponseBodyData {
	s.Status = &v
	return s
}

func (s *CreateKnowledgeBaseResponseBodyData) SetTenantId(v string) *CreateKnowledgeBaseResponseBodyData {
	s.TenantId = &v
	return s
}

func (s *CreateKnowledgeBaseResponseBodyData) SetUpdatedAt(v string) *CreateKnowledgeBaseResponseBodyData {
	s.UpdatedAt = &v
	return s
}

func (s *CreateKnowledgeBaseResponseBodyData) SetWorkspaceId(v string) *CreateKnowledgeBaseResponseBodyData {
	s.WorkspaceId = &v
	return s
}

func (s *CreateKnowledgeBaseResponseBodyData) Validate() error {
	if s.ChunkConfiguration != nil {
		if err := s.ChunkConfiguration.Validate(); err != nil {
			return err
		}
	}
	if s.Encryption != nil {
		if err := s.Encryption.Validate(); err != nil {
			return err
		}
	}
	if s.LastError != nil {
		if err := s.LastError.Validate(); err != nil {
			return err
		}
	}
	if s.MetadataSchema != nil {
		for _, item := range s.MetadataSchema {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Multimodal != nil {
		if err := s.Multimodal.Validate(); err != nil {
			return err
		}
	}
	if s.SearchConfiguration != nil {
		if err := s.SearchConfiguration.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateKnowledgeBaseResponseBodyDataChunkConfiguration struct {
	// The heading level. Required when the strategy is BY_HEADING. Valid values: 1 to 6. Headings with a level less than or equal to this value are used as boundaries. Deeper headings are retained in the body text. Overlong sections fall back to paragraph or sentence chunking. Documents without headings fall back to intelligent chunking. Ignored for other strategies and validated by the backend based on the strategy.
	//
	// example:
	//
	// 2
	HeadingLevel *int32 `json:"headingLevel,omitempty" xml:"headingLevel,omitempty"`
	// The maximum chunk size. Valid values: 1 to 6000 characters. This follows the character length metric of EB, not the token count. If omitted, the server-side default value is used.
	//
	// example:
	//
	// 512
	MaxChunkSize *int32 `json:"maxChunkSize,omitempty" xml:"maxChunkSize,omitempty"`
	// The overlap size. Takes effect only when the strategy is BY_LENGTH. Unit: characters. Default value: 0. Valid values: greater than or equal to 0 and less than the effective maxChunkSize, ensuring the chunk size does not exceed the maximum limit after overlapping. Ignored for other strategies and validated by the backend based on the strategy.
	//
	// example:
	//
	// 40
	OverlapSize *int32 `json:"overlapSize,omitempty" xml:"overlapSize,omitempty"`
	// The text preprocessing rules applied before chunking.
	PreprocessRules *CreateKnowledgeBaseResponseBodyDataChunkConfigurationPreprocessRules `json:"preprocessRules,omitempty" xml:"preprocessRules,omitempty" type:"Struct"`
	// The separator. Required and non-empty when the strategy is BY_SEPARATOR. It matches the literal string as a whole without using regular expressions. Ignored for other strategies.
	//
	// example:
	//
	// \n\n
	Separator *string `json:"separator,omitempty" xml:"separator,omitempty"`
	// The saved chunking strategy. AUTO indicates automatic chunking, and BY_SEPARATOR indicates chunking by separator. BY_LENGTH and BY_HEADING are returned only for backward compatibility with historical configurations. Only AUTO and BY_SEPARATOR are accepted when creating or updating configurations in the current phase.
	//
	// This parameter is required.
	//
	// example:
	//
	// AUTO
	Strategy *string `json:"strategy,omitempty" xml:"strategy,omitempty"`
}

func (s CreateKnowledgeBaseResponseBodyDataChunkConfiguration) String() string {
	return dara.Prettify(s)
}

func (s CreateKnowledgeBaseResponseBodyDataChunkConfiguration) GoString() string {
	return s.String()
}

func (s *CreateKnowledgeBaseResponseBodyDataChunkConfiguration) GetHeadingLevel() *int32 {
	return s.HeadingLevel
}

func (s *CreateKnowledgeBaseResponseBodyDataChunkConfiguration) GetMaxChunkSize() *int32 {
	return s.MaxChunkSize
}

func (s *CreateKnowledgeBaseResponseBodyDataChunkConfiguration) GetOverlapSize() *int32 {
	return s.OverlapSize
}

func (s *CreateKnowledgeBaseResponseBodyDataChunkConfiguration) GetPreprocessRules() *CreateKnowledgeBaseResponseBodyDataChunkConfigurationPreprocessRules {
	return s.PreprocessRules
}

func (s *CreateKnowledgeBaseResponseBodyDataChunkConfiguration) GetSeparator() *string {
	return s.Separator
}

func (s *CreateKnowledgeBaseResponseBodyDataChunkConfiguration) GetStrategy() *string {
	return s.Strategy
}

func (s *CreateKnowledgeBaseResponseBodyDataChunkConfiguration) SetHeadingLevel(v int32) *CreateKnowledgeBaseResponseBodyDataChunkConfiguration {
	s.HeadingLevel = &v
	return s
}

func (s *CreateKnowledgeBaseResponseBodyDataChunkConfiguration) SetMaxChunkSize(v int32) *CreateKnowledgeBaseResponseBodyDataChunkConfiguration {
	s.MaxChunkSize = &v
	return s
}

func (s *CreateKnowledgeBaseResponseBodyDataChunkConfiguration) SetOverlapSize(v int32) *CreateKnowledgeBaseResponseBodyDataChunkConfiguration {
	s.OverlapSize = &v
	return s
}

func (s *CreateKnowledgeBaseResponseBodyDataChunkConfiguration) SetPreprocessRules(v *CreateKnowledgeBaseResponseBodyDataChunkConfigurationPreprocessRules) *CreateKnowledgeBaseResponseBodyDataChunkConfiguration {
	s.PreprocessRules = v
	return s
}

func (s *CreateKnowledgeBaseResponseBodyDataChunkConfiguration) SetSeparator(v string) *CreateKnowledgeBaseResponseBodyDataChunkConfiguration {
	s.Separator = &v
	return s
}

func (s *CreateKnowledgeBaseResponseBodyDataChunkConfiguration) SetStrategy(v string) *CreateKnowledgeBaseResponseBodyDataChunkConfiguration {
	s.Strategy = &v
	return s
}

func (s *CreateKnowledgeBaseResponseBodyDataChunkConfiguration) Validate() error {
	if s.PreprocessRules != nil {
		if err := s.PreprocessRules.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateKnowledgeBaseResponseBodyDataChunkConfigurationPreprocessRules struct {
	// Specifies whether to remove URLs and email addresses during parsing.
	//
	// example:
	//
	// false
	RemoveUrlsAndEmails *bool `json:"removeUrlsAndEmails,omitempty" xml:"removeUrlsAndEmails,omitempty"`
	// Specifies whether to replace consecutive spaces, line breaks, and tabs with a single space.
	//
	// example:
	//
	// true
	ReplaceConsecutiveWhitespace *bool `json:"replaceConsecutiveWhitespace,omitempty" xml:"replaceConsecutiveWhitespace,omitempty"`
}

func (s CreateKnowledgeBaseResponseBodyDataChunkConfigurationPreprocessRules) String() string {
	return dara.Prettify(s)
}

func (s CreateKnowledgeBaseResponseBodyDataChunkConfigurationPreprocessRules) GoString() string {
	return s.String()
}

func (s *CreateKnowledgeBaseResponseBodyDataChunkConfigurationPreprocessRules) GetRemoveUrlsAndEmails() *bool {
	return s.RemoveUrlsAndEmails
}

func (s *CreateKnowledgeBaseResponseBodyDataChunkConfigurationPreprocessRules) GetReplaceConsecutiveWhitespace() *bool {
	return s.ReplaceConsecutiveWhitespace
}

func (s *CreateKnowledgeBaseResponseBodyDataChunkConfigurationPreprocessRules) SetRemoveUrlsAndEmails(v bool) *CreateKnowledgeBaseResponseBodyDataChunkConfigurationPreprocessRules {
	s.RemoveUrlsAndEmails = &v
	return s
}

func (s *CreateKnowledgeBaseResponseBodyDataChunkConfigurationPreprocessRules) SetReplaceConsecutiveWhitespace(v bool) *CreateKnowledgeBaseResponseBodyDataChunkConfigurationPreprocessRules {
	s.ReplaceConsecutiveWhitespace = &v
	return s
}

func (s *CreateKnowledgeBaseResponseBodyDataChunkConfigurationPreprocessRules) Validate() error {
	return dara.Validate(s)
}

type CreateKnowledgeBaseResponseBodyDataEncryption struct {
	// The version of the verified coverage list.
	//
	// example:
	//
	// kb-customer-envelope-index-v1
	CoverageVersion *string `json:"coverageVersion,omitempty" xml:"coverageVersion,omitempty"`
	// The detailed status returned by the current key usage probe is AVAILABLE, ACCESS_DENIED, KEY_DISABLED, KEY_PENDING_DELETION, KEY_NOT_FOUND, or DEPENDENCY_UNAVAILABLE. If no real-time probing is performed, the status is PENDING_VERIFICATION.
	//
	// example:
	//
	// AVAILABLE
	KeyStatus *string `json:"keyStatus,omitempty" xml:"keyStatus,omitempty"`
	// Only the masked key ID used for identification is returned.
	//
	// example:
	//
	// ****b1c2d3
	MaskedKeyId *string `json:"maskedKeyId,omitempty" xml:"maskedKeyId,omitempty"`
	// NONE indicates that resource-level KMS encryption is disabled, PLATFORM_MANAGED indicates platform-managed encryption, and CUSTOMER_MANAGED indicates customer-managed keys.
	//
	// example:
	//
	// CUSTOMER_MANAGED
	Mode *string `json:"mode,omitempty" xml:"mode,omitempty"`
	// Specifies whether protected processing is enabled for the resource. The key is still verified before processing.
	ProtectedProcessingEnabled *bool `json:"protectedProcessingEnabled,omitempty" xml:"protectedProcessingEnabled,omitempty"`
	// Specifies whether the published version of the knowledge base can be queried through existing search endpoints. This is independent of the verification status of the physical encryption of index replicas.
	ProtectedSearchEnabled *bool `json:"protectedSearchEnabled,omitempty" xml:"protectedSearchEnabled,omitempty"`
	// This field is omitted in NONE mode. UNVERIFIED indicates that the coverage is pending verification. ORIGINALS_ONLY indicates original files, ORIGINALS_AND_PROCESSING indicates original files and processed artifacts, and OTS_BASE_TABLES_AND_OSS_BUCKET indicates the default encryption configuration for OTS base tables and OSS buckets.
	//
	// example:
	//
	// ORIGINALS_ONLY
	Scope *string `json:"scope,omitempty" xml:"scope,omitempty"`
}

func (s CreateKnowledgeBaseResponseBodyDataEncryption) String() string {
	return dara.Prettify(s)
}

func (s CreateKnowledgeBaseResponseBodyDataEncryption) GoString() string {
	return s.String()
}

func (s *CreateKnowledgeBaseResponseBodyDataEncryption) GetCoverageVersion() *string {
	return s.CoverageVersion
}

func (s *CreateKnowledgeBaseResponseBodyDataEncryption) GetKeyStatus() *string {
	return s.KeyStatus
}

func (s *CreateKnowledgeBaseResponseBodyDataEncryption) GetMaskedKeyId() *string {
	return s.MaskedKeyId
}

func (s *CreateKnowledgeBaseResponseBodyDataEncryption) GetMode() *string {
	return s.Mode
}

func (s *CreateKnowledgeBaseResponseBodyDataEncryption) GetProtectedProcessingEnabled() *bool {
	return s.ProtectedProcessingEnabled
}

func (s *CreateKnowledgeBaseResponseBodyDataEncryption) GetProtectedSearchEnabled() *bool {
	return s.ProtectedSearchEnabled
}

func (s *CreateKnowledgeBaseResponseBodyDataEncryption) GetScope() *string {
	return s.Scope
}

func (s *CreateKnowledgeBaseResponseBodyDataEncryption) SetCoverageVersion(v string) *CreateKnowledgeBaseResponseBodyDataEncryption {
	s.CoverageVersion = &v
	return s
}

func (s *CreateKnowledgeBaseResponseBodyDataEncryption) SetKeyStatus(v string) *CreateKnowledgeBaseResponseBodyDataEncryption {
	s.KeyStatus = &v
	return s
}

func (s *CreateKnowledgeBaseResponseBodyDataEncryption) SetMaskedKeyId(v string) *CreateKnowledgeBaseResponseBodyDataEncryption {
	s.MaskedKeyId = &v
	return s
}

func (s *CreateKnowledgeBaseResponseBodyDataEncryption) SetMode(v string) *CreateKnowledgeBaseResponseBodyDataEncryption {
	s.Mode = &v
	return s
}

func (s *CreateKnowledgeBaseResponseBodyDataEncryption) SetProtectedProcessingEnabled(v bool) *CreateKnowledgeBaseResponseBodyDataEncryption {
	s.ProtectedProcessingEnabled = &v
	return s
}

func (s *CreateKnowledgeBaseResponseBodyDataEncryption) SetProtectedSearchEnabled(v bool) *CreateKnowledgeBaseResponseBodyDataEncryption {
	s.ProtectedSearchEnabled = &v
	return s
}

func (s *CreateKnowledgeBaseResponseBodyDataEncryption) SetScope(v string) *CreateKnowledgeBaseResponseBodyDataEncryption {
	s.Scope = &v
	return s
}

func (s *CreateKnowledgeBaseResponseBodyDataEncryption) Validate() error {
	return dara.Validate(s)
}

type CreateKnowledgeBaseResponseBodyDataLastError struct {
	// The stable product error code. Internal task identifiers, stack traces, or storage addresses are not returned.
	//
	// example:
	//
	// ProcessingFailed
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The desensitized error summary that can be displayed to users.
	//
	// example:
	//
	// File parsing failed
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
}

func (s CreateKnowledgeBaseResponseBodyDataLastError) String() string {
	return dara.Prettify(s)
}

func (s CreateKnowledgeBaseResponseBodyDataLastError) GoString() string {
	return s.String()
}

func (s *CreateKnowledgeBaseResponseBodyDataLastError) GetCode() *string {
	return s.Code
}

func (s *CreateKnowledgeBaseResponseBodyDataLastError) GetMessage() *string {
	return s.Message
}

func (s *CreateKnowledgeBaseResponseBodyDataLastError) SetCode(v string) *CreateKnowledgeBaseResponseBodyDataLastError {
	s.Code = &v
	return s
}

func (s *CreateKnowledgeBaseResponseBodyDataLastError) SetMessage(v string) *CreateKnowledgeBaseResponseBodyDataLastError {
	s.Message = &v
	return s
}

func (s *CreateKnowledgeBaseResponseBodyDataLastError) Validate() error {
	return dara.Validate(s)
}

type CreateKnowledgeBaseResponseBodyDataMetadataSchema struct {
	// The name of the metadata field for the knowledge base within the workspace. It must be unique within the same schema and cannot occupy system-controlled fields.
	//
	// This parameter is required.
	//
	// example:
	//
	// department
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The type of the field. Valid values: STRING, LONG, DOUBLE, BOOLEAN, or DATETIME. The string values uploaded and updated are parsed by the backend based on this type. Nested objects are not accepted.
	//
	// This parameter is required.
	//
	// example:
	//
	// STRING
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
	// The fixed value or system variable name. The following variables are retained: DOCUMENT_NAME, FILE_TYPE, FILE_SIZE, DOCUMENT_UPLOAD_TIME, SOURCE_TYPE, SOURCE_URI, and SOURCE_MODIFIED_TIME. DOCUMENT_	- refers to the original asset in this operation, and the variable names are retained for EB compatibility.
	//
	// example:
	//
	// engineering
	Value *string `json:"value,omitempty" xml:"value,omitempty"`
	// CONSTANT indicates a constant value. If the value is not empty, a fixed value is used. If no value is configured, the value is assigned during upload. SYSTEM_VARIABLE indicates that the value is generated by the system and cannot be overwritten by the user. You cannot modify the schema after creation.
	//
	// This parameter is required.
	//
	// example:
	//
	// CONSTANT
	ValueMode *string `json:"valueMode,omitempty" xml:"valueMode,omitempty"`
}

func (s CreateKnowledgeBaseResponseBodyDataMetadataSchema) String() string {
	return dara.Prettify(s)
}

func (s CreateKnowledgeBaseResponseBodyDataMetadataSchema) GoString() string {
	return s.String()
}

func (s *CreateKnowledgeBaseResponseBodyDataMetadataSchema) GetName() *string {
	return s.Name
}

func (s *CreateKnowledgeBaseResponseBodyDataMetadataSchema) GetType() *string {
	return s.Type
}

func (s *CreateKnowledgeBaseResponseBodyDataMetadataSchema) GetValue() *string {
	return s.Value
}

func (s *CreateKnowledgeBaseResponseBodyDataMetadataSchema) GetValueMode() *string {
	return s.ValueMode
}

func (s *CreateKnowledgeBaseResponseBodyDataMetadataSchema) SetName(v string) *CreateKnowledgeBaseResponseBodyDataMetadataSchema {
	s.Name = &v
	return s
}

func (s *CreateKnowledgeBaseResponseBodyDataMetadataSchema) SetType(v string) *CreateKnowledgeBaseResponseBodyDataMetadataSchema {
	s.Type = &v
	return s
}

func (s *CreateKnowledgeBaseResponseBodyDataMetadataSchema) SetValue(v string) *CreateKnowledgeBaseResponseBodyDataMetadataSchema {
	s.Value = &v
	return s
}

func (s *CreateKnowledgeBaseResponseBodyDataMetadataSchema) SetValueMode(v string) *CreateKnowledgeBaseResponseBodyDataMetadataSchema {
	s.ValueMode = &v
	return s
}

func (s *CreateKnowledgeBaseResponseBodyDataMetadataSchema) Validate() error {
	return dara.Validate(s)
}

type CreateKnowledgeBaseResponseBodyDataMultimodal struct {
	// The allowed file types for upload. If this parameter is omitted or an empty array is passed during creation, all four types (DOCUMENT, IMAGE, AUDIO, and VIDEO) are supported by default. If a non-empty array is passed, only the listed types can be uploaded, and duplicates are not allowed. Pass ["DOCUMENT"] to allow only documents, or ["IMAGE"] to allow only standalone images. If document upload is allowed, omitting IMAGE does not affect the extraction and retrieval of embedded images in documents. This setting does not restrict query inputs. The response returns the actual allowed upload types.
	//
	// example:
	//
	// ["IMAGE","VIDEO"]
	AssetTypes []*string `json:"assetTypes,omitempty" xml:"assetTypes,omitempty" type:"Repeated"`
	// Applies to images embedded in documents and standalone images. Omit image when you use the default configurations.
	Image *CreateKnowledgeBaseResponseBodyDataMultimodalImage `json:"image,omitempty" xml:"image,omitempty" type:"Struct"`
	// The text embedding model, dimensions, and chunking configuration in custom mode. This parameter can be omitted during creation. This field is not returned in intelligent mode.
	Text *CreateKnowledgeBaseResponseBodyDataMultimodalText `json:"text,omitempty" xml:"text,omitempty" type:"Struct"`
	// Settings can be configured only when VIDEO is allowed to be uploaded. Omit video when you use the default configurations.
	Video *CreateKnowledgeBaseResponseBodyDataMultimodalVideo `json:"video,omitempty" xml:"video,omitempty" type:"Struct"`
}

func (s CreateKnowledgeBaseResponseBodyDataMultimodal) String() string {
	return dara.Prettify(s)
}

func (s CreateKnowledgeBaseResponseBodyDataMultimodal) GoString() string {
	return s.String()
}

func (s *CreateKnowledgeBaseResponseBodyDataMultimodal) GetAssetTypes() []*string {
	return s.AssetTypes
}

func (s *CreateKnowledgeBaseResponseBodyDataMultimodal) GetImage() *CreateKnowledgeBaseResponseBodyDataMultimodalImage {
	return s.Image
}

func (s *CreateKnowledgeBaseResponseBodyDataMultimodal) GetText() *CreateKnowledgeBaseResponseBodyDataMultimodalText {
	return s.Text
}

func (s *CreateKnowledgeBaseResponseBodyDataMultimodal) GetVideo() *CreateKnowledgeBaseResponseBodyDataMultimodalVideo {
	return s.Video
}

func (s *CreateKnowledgeBaseResponseBodyDataMultimodal) SetAssetTypes(v []*string) *CreateKnowledgeBaseResponseBodyDataMultimodal {
	s.AssetTypes = v
	return s
}

func (s *CreateKnowledgeBaseResponseBodyDataMultimodal) SetImage(v *CreateKnowledgeBaseResponseBodyDataMultimodalImage) *CreateKnowledgeBaseResponseBodyDataMultimodal {
	s.Image = v
	return s
}

func (s *CreateKnowledgeBaseResponseBodyDataMultimodal) SetText(v *CreateKnowledgeBaseResponseBodyDataMultimodalText) *CreateKnowledgeBaseResponseBodyDataMultimodal {
	s.Text = v
	return s
}

func (s *CreateKnowledgeBaseResponseBodyDataMultimodal) SetVideo(v *CreateKnowledgeBaseResponseBodyDataMultimodalVideo) *CreateKnowledgeBaseResponseBodyDataMultimodal {
	s.Video = v
	return s
}

func (s *CreateKnowledgeBaseResponseBodyDataMultimodal) Validate() error {
	if s.Image != nil {
		if err := s.Image.Validate(); err != nil {
			return err
		}
	}
	if s.Text != nil {
		if err := s.Text.Validate(); err != nil {
			return err
		}
	}
	if s.Video != nil {
		if err := s.Video.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateKnowledgeBaseResponseBodyDataMultimodalImage struct {
	// The image chunking strategy. AUTO allows the system to chunk images automatically. SINGLE_IMAGE creates one chunk per image. The default value is AUTO in intelligent mode and SINGLE_IMAGE in custom mode.
	//
	// example:
	//
	// SINGLE_IMAGE
	ChunkStrategy *string `json:"chunkStrategy,omitempty" xml:"chunkStrategy,omitempty"`
	// The image embedding dimension. If omitted, the system selects the dimension, and the current default value is 1024. qwen3-vl-embedding supports 256, 512, 768, 1024, 1536, 2048, and 2560. qwen2.5-vl-embedding supports 512, 768, 1024, and 2048. tongyi-embedding-vision-plus supports 64, 128, 256, 512, 1024, and 1152.
	//
	// example:
	//
	// 1024
	EmbeddingDimension *int32 `json:"embeddingDimension,omitempty" xml:"embeddingDimension,omitempty"`
	// The embedding model shared by embedded images in documents and standalone images. If omitted, the model is selected based on the region of the knowledge base. Select a model available in the current region.
	//
	// example:
	//
	// qwen3-vl-embedding
	EmbeddingModel *string `json:"embeddingModel,omitempty" xml:"embeddingModel,omitempty"`
}

func (s CreateKnowledgeBaseResponseBodyDataMultimodalImage) String() string {
	return dara.Prettify(s)
}

func (s CreateKnowledgeBaseResponseBodyDataMultimodalImage) GoString() string {
	return s.String()
}

func (s *CreateKnowledgeBaseResponseBodyDataMultimodalImage) GetChunkStrategy() *string {
	return s.ChunkStrategy
}

func (s *CreateKnowledgeBaseResponseBodyDataMultimodalImage) GetEmbeddingDimension() *int32 {
	return s.EmbeddingDimension
}

func (s *CreateKnowledgeBaseResponseBodyDataMultimodalImage) GetEmbeddingModel() *string {
	return s.EmbeddingModel
}

func (s *CreateKnowledgeBaseResponseBodyDataMultimodalImage) SetChunkStrategy(v string) *CreateKnowledgeBaseResponseBodyDataMultimodalImage {
	s.ChunkStrategy = &v
	return s
}

func (s *CreateKnowledgeBaseResponseBodyDataMultimodalImage) SetEmbeddingDimension(v int32) *CreateKnowledgeBaseResponseBodyDataMultimodalImage {
	s.EmbeddingDimension = &v
	return s
}

func (s *CreateKnowledgeBaseResponseBodyDataMultimodalImage) SetEmbeddingModel(v string) *CreateKnowledgeBaseResponseBodyDataMultimodalImage {
	s.EmbeddingModel = &v
	return s
}

func (s *CreateKnowledgeBaseResponseBodyDataMultimodalImage) Validate() error {
	return dara.Validate(s)
}

type CreateKnowledgeBaseResponseBodyDataMultimodalText struct {
	// The text chunking configuration. Automatic chunking is used by default. Modifications apply to newly uploaded or reprocessed documents.
	ChunkConfiguration *CreateKnowledgeBaseResponseBodyDataMultimodalTextChunkConfiguration `json:"chunkConfiguration,omitempty" xml:"chunkConfiguration,omitempty" type:"Struct"`
	// The text embedding dimension. The default value is 1024. text-embedding-v3 supports 64, 128, 256, 512, 768, and 1024. text-embedding-v4 supports 64, 128, 256, 512, 768, 1024, 1536, and 2048. qwen3.7-text-embedding supports 256, 512, 768, 1024, 1536, 2048, and 2560. qwen3.7-text-embedding-flash supports 256, 512, 768, and 1024. This parameter cannot be modified after creation.
	//
	// example:
	//
	// 1024
	EmbeddingDimension *int32 `json:"embeddingDimension,omitempty" xml:"embeddingDimension,omitempty"`
	// The text embedding model. Optional in custom mode. If omitted, the default value is text-embedding-v4. Omit this parameter in intelligent mode. This parameter cannot be modified after creation.
	//
	// example:
	//
	// text-embedding-v4
	EmbeddingModel *string `json:"embeddingModel,omitempty" xml:"embeddingModel,omitempty"`
}

func (s CreateKnowledgeBaseResponseBodyDataMultimodalText) String() string {
	return dara.Prettify(s)
}

func (s CreateKnowledgeBaseResponseBodyDataMultimodalText) GoString() string {
	return s.String()
}

func (s *CreateKnowledgeBaseResponseBodyDataMultimodalText) GetChunkConfiguration() *CreateKnowledgeBaseResponseBodyDataMultimodalTextChunkConfiguration {
	return s.ChunkConfiguration
}

func (s *CreateKnowledgeBaseResponseBodyDataMultimodalText) GetEmbeddingDimension() *int32 {
	return s.EmbeddingDimension
}

func (s *CreateKnowledgeBaseResponseBodyDataMultimodalText) GetEmbeddingModel() *string {
	return s.EmbeddingModel
}

func (s *CreateKnowledgeBaseResponseBodyDataMultimodalText) SetChunkConfiguration(v *CreateKnowledgeBaseResponseBodyDataMultimodalTextChunkConfiguration) *CreateKnowledgeBaseResponseBodyDataMultimodalText {
	s.ChunkConfiguration = v
	return s
}

func (s *CreateKnowledgeBaseResponseBodyDataMultimodalText) SetEmbeddingDimension(v int32) *CreateKnowledgeBaseResponseBodyDataMultimodalText {
	s.EmbeddingDimension = &v
	return s
}

func (s *CreateKnowledgeBaseResponseBodyDataMultimodalText) SetEmbeddingModel(v string) *CreateKnowledgeBaseResponseBodyDataMultimodalText {
	s.EmbeddingModel = &v
	return s
}

func (s *CreateKnowledgeBaseResponseBodyDataMultimodalText) Validate() error {
	if s.ChunkConfiguration != nil {
		if err := s.ChunkConfiguration.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateKnowledgeBaseResponseBodyDataMultimodalTextChunkConfiguration struct {
	// The heading level for chunking. Takes effect only when the strategy is BY_HEADING. Valid values: 1 to 6. Headings with a level less than or equal to this value are used as chunk boundaries.
	//
	// example:
	//
	// 2
	HeadingLevel *int32 `json:"headingLevel,omitempty" xml:"headingLevel,omitempty"`
	// The maximum number of characters per chunk. Valid values: 1 to 6000. Default value: 512.
	//
	// example:
	//
	// 1024
	MaxChunkSize *int32 `json:"maxChunkSize,omitempty" xml:"maxChunkSize,omitempty"`
	// The overlap size. Takes effect only when the strategy is BY_LENGTH. The number of overlapping characters between adjacent chunks. Valid values: greater than or equal to 0 and less than maxChunkSize. Default value: 0.
	//
	// example:
	//
	// 40
	OverlapSize *int32 `json:"overlapSize,omitempty" xml:"overlapSize,omitempty"`
	// The text preprocessing rules applied before chunking.
	PreprocessRules *CreateKnowledgeBaseResponseBodyDataMultimodalTextChunkConfigurationPreprocessRules `json:"preprocessRules,omitempty" xml:"preprocessRules,omitempty" type:"Struct"`
	// The separator. Required and non-empty when the strategy is BY_SEPARATOR. It matches the literal string as a whole without using regular expressions. Ignored for other strategies.
	//
	// example:
	//
	// \n\n
	Separator *string `json:"separator,omitempty" xml:"separator,omitempty"`
	// The chunking strategy. If omitted, the default value is AUTO, which chunks text automatically based on content. BY_SEPARATOR chunks text based on separators.
	//
	// example:
	//
	// AUTO
	Strategy *string `json:"strategy,omitempty" xml:"strategy,omitempty"`
}

func (s CreateKnowledgeBaseResponseBodyDataMultimodalTextChunkConfiguration) String() string {
	return dara.Prettify(s)
}

func (s CreateKnowledgeBaseResponseBodyDataMultimodalTextChunkConfiguration) GoString() string {
	return s.String()
}

func (s *CreateKnowledgeBaseResponseBodyDataMultimodalTextChunkConfiguration) GetHeadingLevel() *int32 {
	return s.HeadingLevel
}

func (s *CreateKnowledgeBaseResponseBodyDataMultimodalTextChunkConfiguration) GetMaxChunkSize() *int32 {
	return s.MaxChunkSize
}

func (s *CreateKnowledgeBaseResponseBodyDataMultimodalTextChunkConfiguration) GetOverlapSize() *int32 {
	return s.OverlapSize
}

func (s *CreateKnowledgeBaseResponseBodyDataMultimodalTextChunkConfiguration) GetPreprocessRules() *CreateKnowledgeBaseResponseBodyDataMultimodalTextChunkConfigurationPreprocessRules {
	return s.PreprocessRules
}

func (s *CreateKnowledgeBaseResponseBodyDataMultimodalTextChunkConfiguration) GetSeparator() *string {
	return s.Separator
}

func (s *CreateKnowledgeBaseResponseBodyDataMultimodalTextChunkConfiguration) GetStrategy() *string {
	return s.Strategy
}

func (s *CreateKnowledgeBaseResponseBodyDataMultimodalTextChunkConfiguration) SetHeadingLevel(v int32) *CreateKnowledgeBaseResponseBodyDataMultimodalTextChunkConfiguration {
	s.HeadingLevel = &v
	return s
}

func (s *CreateKnowledgeBaseResponseBodyDataMultimodalTextChunkConfiguration) SetMaxChunkSize(v int32) *CreateKnowledgeBaseResponseBodyDataMultimodalTextChunkConfiguration {
	s.MaxChunkSize = &v
	return s
}

func (s *CreateKnowledgeBaseResponseBodyDataMultimodalTextChunkConfiguration) SetOverlapSize(v int32) *CreateKnowledgeBaseResponseBodyDataMultimodalTextChunkConfiguration {
	s.OverlapSize = &v
	return s
}

func (s *CreateKnowledgeBaseResponseBodyDataMultimodalTextChunkConfiguration) SetPreprocessRules(v *CreateKnowledgeBaseResponseBodyDataMultimodalTextChunkConfigurationPreprocessRules) *CreateKnowledgeBaseResponseBodyDataMultimodalTextChunkConfiguration {
	s.PreprocessRules = v
	return s
}

func (s *CreateKnowledgeBaseResponseBodyDataMultimodalTextChunkConfiguration) SetSeparator(v string) *CreateKnowledgeBaseResponseBodyDataMultimodalTextChunkConfiguration {
	s.Separator = &v
	return s
}

func (s *CreateKnowledgeBaseResponseBodyDataMultimodalTextChunkConfiguration) SetStrategy(v string) *CreateKnowledgeBaseResponseBodyDataMultimodalTextChunkConfiguration {
	s.Strategy = &v
	return s
}

func (s *CreateKnowledgeBaseResponseBodyDataMultimodalTextChunkConfiguration) Validate() error {
	if s.PreprocessRules != nil {
		if err := s.PreprocessRules.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateKnowledgeBaseResponseBodyDataMultimodalTextChunkConfigurationPreprocessRules struct {
	// Specifies whether to remove URLs and email addresses during parsing.
	//
	// example:
	//
	// false
	RemoveUrlsAndEmails *bool `json:"removeUrlsAndEmails,omitempty" xml:"removeUrlsAndEmails,omitempty"`
	// Specifies whether to replace consecutive spaces, line breaks, and tabs with a single space.
	//
	// example:
	//
	// true
	ReplaceConsecutiveWhitespace *bool `json:"replaceConsecutiveWhitespace,omitempty" xml:"replaceConsecutiveWhitespace,omitempty"`
}

func (s CreateKnowledgeBaseResponseBodyDataMultimodalTextChunkConfigurationPreprocessRules) String() string {
	return dara.Prettify(s)
}

func (s CreateKnowledgeBaseResponseBodyDataMultimodalTextChunkConfigurationPreprocessRules) GoString() string {
	return s.String()
}

func (s *CreateKnowledgeBaseResponseBodyDataMultimodalTextChunkConfigurationPreprocessRules) GetRemoveUrlsAndEmails() *bool {
	return s.RemoveUrlsAndEmails
}

func (s *CreateKnowledgeBaseResponseBodyDataMultimodalTextChunkConfigurationPreprocessRules) GetReplaceConsecutiveWhitespace() *bool {
	return s.ReplaceConsecutiveWhitespace
}

func (s *CreateKnowledgeBaseResponseBodyDataMultimodalTextChunkConfigurationPreprocessRules) SetRemoveUrlsAndEmails(v bool) *CreateKnowledgeBaseResponseBodyDataMultimodalTextChunkConfigurationPreprocessRules {
	s.RemoveUrlsAndEmails = &v
	return s
}

func (s *CreateKnowledgeBaseResponseBodyDataMultimodalTextChunkConfigurationPreprocessRules) SetReplaceConsecutiveWhitespace(v bool) *CreateKnowledgeBaseResponseBodyDataMultimodalTextChunkConfigurationPreprocessRules {
	s.ReplaceConsecutiveWhitespace = &v
	return s
}

func (s *CreateKnowledgeBaseResponseBodyDataMultimodalTextChunkConfigurationPreprocessRules) Validate() error {
	return dara.Validate(s)
}

type CreateKnowledgeBaseResponseBodyDataMultimodalVideo struct {
	// The video chunking strategy. The default value is AUTO, which chunks videos automatically based on content. If FIXED_DURATION is explicitly specified, videos are chunked by a fixed duration, and the last chunk retains the remaining duration.
	//
	// example:
	//
	// AUTO
	ChunkStrategy *string `json:"chunkStrategy,omitempty" xml:"chunkStrategy,omitempty"`
	// The image embedding dimension. If omitted, the system selects the dimension, and the current default value is 1024. qwen3-vl-embedding supports 256, 512, 768, 1024, 1536, 2048, and 2560. qwen2.5-vl-embedding supports 512, 768, 1024, and 2048. tongyi-embedding-vision-plus supports 64, 128, 256, 512, 1024, and 1152.
	//
	// example:
	//
	// 1024
	EmbeddingDimension *int32 `json:"embeddingDimension,omitempty" xml:"embeddingDimension,omitempty"`
	// The embedding model used for video chunk frames. If omitted, the model is selected based on the region of the knowledge base. Select a model available in the current region.
	//
	// example:
	//
	// qwen3-vl-embedding
	EmbeddingModel *string `json:"embeddingModel,omitempty" xml:"embeddingModel,omitempty"`
	// The video chunk duration in seconds. Required only when chunkStrategy is set to FIXED_DURATION. Valid values: integers from 1 to 600. Do not pass this parameter when automatic chunking is used.
	//
	// example:
	//
	// 6
	SegmentSeconds *int32 `json:"segmentSeconds,omitempty" xml:"segmentSeconds,omitempty"`
}

func (s CreateKnowledgeBaseResponseBodyDataMultimodalVideo) String() string {
	return dara.Prettify(s)
}

func (s CreateKnowledgeBaseResponseBodyDataMultimodalVideo) GoString() string {
	return s.String()
}

func (s *CreateKnowledgeBaseResponseBodyDataMultimodalVideo) GetChunkStrategy() *string {
	return s.ChunkStrategy
}

func (s *CreateKnowledgeBaseResponseBodyDataMultimodalVideo) GetEmbeddingDimension() *int32 {
	return s.EmbeddingDimension
}

func (s *CreateKnowledgeBaseResponseBodyDataMultimodalVideo) GetEmbeddingModel() *string {
	return s.EmbeddingModel
}

func (s *CreateKnowledgeBaseResponseBodyDataMultimodalVideo) GetSegmentSeconds() *int32 {
	return s.SegmentSeconds
}

func (s *CreateKnowledgeBaseResponseBodyDataMultimodalVideo) SetChunkStrategy(v string) *CreateKnowledgeBaseResponseBodyDataMultimodalVideo {
	s.ChunkStrategy = &v
	return s
}

func (s *CreateKnowledgeBaseResponseBodyDataMultimodalVideo) SetEmbeddingDimension(v int32) *CreateKnowledgeBaseResponseBodyDataMultimodalVideo {
	s.EmbeddingDimension = &v
	return s
}

func (s *CreateKnowledgeBaseResponseBodyDataMultimodalVideo) SetEmbeddingModel(v string) *CreateKnowledgeBaseResponseBodyDataMultimodalVideo {
	s.EmbeddingModel = &v
	return s
}

func (s *CreateKnowledgeBaseResponseBodyDataMultimodalVideo) SetSegmentSeconds(v int32) *CreateKnowledgeBaseResponseBodyDataMultimodalVideo {
	s.SegmentSeconds = &v
	return s
}

func (s *CreateKnowledgeBaseResponseBodyDataMultimodalVideo) Validate() error {
	return dara.Validate(s)
}

type CreateKnowledgeBaseResponseBodyDataSearchConfiguration struct {
	// KEYWORD indicates keyword retrieval, VECTOR indicates vector retrieval, and HYBRID indicates hybrid retrieval. The request configuration takes precedence over the knowledge base configuration. If neither is configured, HYBRID is used.
	//
	// example:
	//
	// HYBRID
	Mode *string `json:"mode,omitempty" xml:"mode,omitempty"`
	// The rank fusion algorithm. RRF indicates reciprocal rank fusion, and WEIGHTED indicates weighted normalization fusion. This parameter takes effect only when the search mode is HYBRID. The default value is RRF.
	//
	// example:
	//
	// RRF
	RankAlgorithm *string `json:"rankAlgorithm,omitempty" xml:"rankAlgorithm,omitempty"`
	// Specifies whether reranking is enabled by default. This parameter applies to all three search modes. If explicitly specified in the request, the request parameter overrides this configuration. If neither is configured, the default value is false.
	//
	// example:
	//
	// false
	RerankEnabled *bool `json:"rerankEnabled,omitempty" xml:"rerankEnabled,omitempty"`
	// The reranking model. Supported models include qwen3-rerank, qwen3.7-text-rerank, gte-rerank-v2, and qwen3-vl-rerank. The request parameter takes precedence over this configuration. If neither is configured, qwen3-rerank is used.
	//
	// example:
	//
	// qwen3-rerank
	RerankModel *string `json:"rerankModel,omitempty" xml:"rerankModel,omitempty"`
	// The k parameter for RRF. The default value is 60. The value must be greater than 0.
	//
	// example:
	//
	// 60
	RrfK *int32 `json:"rrfK,omitempty" xml:"rrfK,omitempty"`
	// The maximum number of results to return. Up to 100 results can be returned. The request parameter takes precedence over the knowledge base configuration. If neither is configured, the default value is 10. The actual number of returned results may be less than this value after filtering by permissions and published versions.
	//
	// example:
	//
	// 20
	TopK *int32 `json:"topK,omitempty" xml:"topK,omitempty"`
	// The vector weight for the WEIGHTED algorithm. The default value is 0.7. The keyword weight is calculated by subtracting this value from 1.
	//
	// example:
	//
	// 0.7
	VectorWeight *float64 `json:"vectorWeight,omitempty" xml:"vectorWeight,omitempty"`
}

func (s CreateKnowledgeBaseResponseBodyDataSearchConfiguration) String() string {
	return dara.Prettify(s)
}

func (s CreateKnowledgeBaseResponseBodyDataSearchConfiguration) GoString() string {
	return s.String()
}

func (s *CreateKnowledgeBaseResponseBodyDataSearchConfiguration) GetMode() *string {
	return s.Mode
}

func (s *CreateKnowledgeBaseResponseBodyDataSearchConfiguration) GetRankAlgorithm() *string {
	return s.RankAlgorithm
}

func (s *CreateKnowledgeBaseResponseBodyDataSearchConfiguration) GetRerankEnabled() *bool {
	return s.RerankEnabled
}

func (s *CreateKnowledgeBaseResponseBodyDataSearchConfiguration) GetRerankModel() *string {
	return s.RerankModel
}

func (s *CreateKnowledgeBaseResponseBodyDataSearchConfiguration) GetRrfK() *int32 {
	return s.RrfK
}

func (s *CreateKnowledgeBaseResponseBodyDataSearchConfiguration) GetTopK() *int32 {
	return s.TopK
}

func (s *CreateKnowledgeBaseResponseBodyDataSearchConfiguration) GetVectorWeight() *float64 {
	return s.VectorWeight
}

func (s *CreateKnowledgeBaseResponseBodyDataSearchConfiguration) SetMode(v string) *CreateKnowledgeBaseResponseBodyDataSearchConfiguration {
	s.Mode = &v
	return s
}

func (s *CreateKnowledgeBaseResponseBodyDataSearchConfiguration) SetRankAlgorithm(v string) *CreateKnowledgeBaseResponseBodyDataSearchConfiguration {
	s.RankAlgorithm = &v
	return s
}

func (s *CreateKnowledgeBaseResponseBodyDataSearchConfiguration) SetRerankEnabled(v bool) *CreateKnowledgeBaseResponseBodyDataSearchConfiguration {
	s.RerankEnabled = &v
	return s
}

func (s *CreateKnowledgeBaseResponseBodyDataSearchConfiguration) SetRerankModel(v string) *CreateKnowledgeBaseResponseBodyDataSearchConfiguration {
	s.RerankModel = &v
	return s
}

func (s *CreateKnowledgeBaseResponseBodyDataSearchConfiguration) SetRrfK(v int32) *CreateKnowledgeBaseResponseBodyDataSearchConfiguration {
	s.RrfK = &v
	return s
}

func (s *CreateKnowledgeBaseResponseBodyDataSearchConfiguration) SetTopK(v int32) *CreateKnowledgeBaseResponseBodyDataSearchConfiguration {
	s.TopK = &v
	return s
}

func (s *CreateKnowledgeBaseResponseBodyDataSearchConfiguration) SetVectorWeight(v float64) *CreateKnowledgeBaseResponseBodyDataSearchConfiguration {
	s.VectorWeight = &v
	return s
}

func (s *CreateKnowledgeBaseResponseBodyDataSearchConfiguration) Validate() error {
	return dara.Validate(s)
}

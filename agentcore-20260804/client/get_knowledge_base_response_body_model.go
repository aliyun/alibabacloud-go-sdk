// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetKnowledgeBaseResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *GetKnowledgeBaseResponseBody
	GetCode() *string
	SetData(v *GetKnowledgeBaseResponseBodyData) *GetKnowledgeBaseResponseBody
	GetData() *GetKnowledgeBaseResponseBodyData
	SetHttpStatusCode(v int32) *GetKnowledgeBaseResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *GetKnowledgeBaseResponseBody
	GetMessage() *string
	SetRequestId(v string) *GetKnowledgeBaseResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *GetKnowledgeBaseResponseBody
	GetSuccess() *bool
}

type GetKnowledgeBaseResponseBody struct {
	// The stable result code.
	//
	// example:
	//
	// SUCCESS
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The details of the specified knowledge base.
	Data *GetKnowledgeBaseResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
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

func (s GetKnowledgeBaseResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetKnowledgeBaseResponseBody) GoString() string {
	return s.String()
}

func (s *GetKnowledgeBaseResponseBody) GetCode() *string {
	return s.Code
}

func (s *GetKnowledgeBaseResponseBody) GetData() *GetKnowledgeBaseResponseBodyData {
	return s.Data
}

func (s *GetKnowledgeBaseResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *GetKnowledgeBaseResponseBody) GetMessage() *string {
	return s.Message
}

func (s *GetKnowledgeBaseResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetKnowledgeBaseResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *GetKnowledgeBaseResponseBody) SetCode(v string) *GetKnowledgeBaseResponseBody {
	s.Code = &v
	return s
}

func (s *GetKnowledgeBaseResponseBody) SetData(v *GetKnowledgeBaseResponseBodyData) *GetKnowledgeBaseResponseBody {
	s.Data = v
	return s
}

func (s *GetKnowledgeBaseResponseBody) SetHttpStatusCode(v int32) *GetKnowledgeBaseResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *GetKnowledgeBaseResponseBody) SetMessage(v string) *GetKnowledgeBaseResponseBody {
	s.Message = &v
	return s
}

func (s *GetKnowledgeBaseResponseBody) SetRequestId(v string) *GetKnowledgeBaseResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetKnowledgeBaseResponseBody) SetSuccess(v bool) *GetKnowledgeBaseResponseBody {
	s.Success = &v
	return s
}

func (s *GetKnowledgeBaseResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetKnowledgeBaseResponseBodyData struct {
	// Specifies whether asset tags can be set and filtered by using the tags parameter of SearchKnowledgeBase.
	//
	// example:
	//
	// true
	AssetTagsEnabled *bool `json:"assetTagsEnabled,omitempty" xml:"assetTagsEnabled,omitempty"`
	// Deprecated
	//
	// The valid configuration with default values resolved. This configuration affects only subsequently uploaded or explicitly reprocessed assets.
	ChunkConfiguration *GetKnowledgeBaseResponseBodyDataChunkConfiguration `json:"chunkConfiguration,omitempty" xml:"chunkConfiguration,omitempty" type:"Struct"`
	// The configuration mode selected during creation. AUTO indicates intelligent configuration, and CUSTOM indicates custom configuration. The mode cannot be switched after creation.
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
	Encryption *GetKnowledgeBaseResponseBodyDataEncryption `json:"encryption,omitempty" xml:"encryption,omitempty" type:"Struct"`
	// The stable knowledge base ID generated by the platform. It is persistently bound to the tenantId and workspaceId. Queries and modifications must verify all three identifiers simultaneously. Access based solely on the ID is not allowed.
	//
	// example:
	//
	// kb-001
	KnowledgeBaseId *string `json:"knowledgeBaseId,omitempty" xml:"knowledgeBaseId,omitempty"`
	// The desensitized error summary when a lifecycle operation fails.
	//
	// if can be null:
	// true
	LastError *GetKnowledgeBaseResponseBodyDataLastError `json:"lastError,omitempty" xml:"lastError,omitempty" type:"Struct"`
	// The metadata field definition. It is determined during creation and cannot be modified afterward. It includes configurations for constants or system variables.
	MetadataSchema []*GetKnowledgeBaseResponseBodyDataMetadataSchema `json:"metadataSchema,omitempty" xml:"metadataSchema,omitempty" type:"Repeated"`
	// In intelligent mode, only the multimodal switch enabled and the actually allowed file types assetTypes are returned. In custom mode, text configuration is returned through multimodal.text, and the enabled image, audio, and video configurations are returned. When you create a knowledge base, if you pass any of embeddingModel, embeddingDimension, or chunkConfiguration at the top level, the response also returns these three items at the top level. Updates do not change the return location.
	Multimodal *GetKnowledgeBaseResponseBodyDataMultimodal `json:"multimodal,omitempty" xml:"multimodal,omitempty" type:"Struct"`
	// The display name of the knowledge base.
	//
	// example:
	//
	// product-docs
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The region where the knowledge base is located. This is consistent with the workspace to which it belongs and is maintained by the server.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"regionId,omitempty" xml:"regionId,omitempty"`
	// The valid search configuration with platform default values resolved. This configuration can be overridden by a single search request.
	SearchConfiguration *GetKnowledgeBaseResponseBodyDataSearchConfiguration `json:"searchConfiguration,omitempty" xml:"searchConfiguration,omitempty" type:"Struct"`
	// You can call the GetKnowledgeBase and ListKnowledgeBases operations to query the creation progress. Creating indicates that the knowledge base is being created. Active indicates that the knowledge base is created. CreateFailed indicates that the creation failed. The deletion acceptance response may return Deleting, DeleteFailed, or Deleted. After a deletion request is accepted, GetKnowledgeBase returns a resource not found error, ListKnowledgeBases no longer displays the resource, and the backend continues to clean up the resource. For the cause of a creation failure, see lastError.
	//
	// example:
	//
	// Active
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The read-only tenant ownership. It is resolved by Magic based on the trusted gateway call identity and bound during creation. It is consistent with the tenant of the workspace to which the resource belongs. Client-specified or modified values are not accepted.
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

func (s GetKnowledgeBaseResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetKnowledgeBaseResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetKnowledgeBaseResponseBodyData) GetAssetTagsEnabled() *bool {
	return s.AssetTagsEnabled
}

func (s *GetKnowledgeBaseResponseBodyData) GetChunkConfiguration() *GetKnowledgeBaseResponseBodyDataChunkConfiguration {
	return s.ChunkConfiguration
}

func (s *GetKnowledgeBaseResponseBodyData) GetConfigurationMode() *string {
	return s.ConfigurationMode
}

func (s *GetKnowledgeBaseResponseBodyData) GetCreatedAt() *string {
	return s.CreatedAt
}

func (s *GetKnowledgeBaseResponseBodyData) GetDescription() *string {
	return s.Description
}

func (s *GetKnowledgeBaseResponseBodyData) GetEmbeddingDimension() *int32 {
	return s.EmbeddingDimension
}

func (s *GetKnowledgeBaseResponseBodyData) GetEmbeddingModel() *string {
	return s.EmbeddingModel
}

func (s *GetKnowledgeBaseResponseBodyData) GetEncryption() *GetKnowledgeBaseResponseBodyDataEncryption {
	return s.Encryption
}

func (s *GetKnowledgeBaseResponseBodyData) GetKnowledgeBaseId() *string {
	return s.KnowledgeBaseId
}

func (s *GetKnowledgeBaseResponseBodyData) GetLastError() *GetKnowledgeBaseResponseBodyDataLastError {
	return s.LastError
}

func (s *GetKnowledgeBaseResponseBodyData) GetMetadataSchema() []*GetKnowledgeBaseResponseBodyDataMetadataSchema {
	return s.MetadataSchema
}

func (s *GetKnowledgeBaseResponseBodyData) GetMultimodal() *GetKnowledgeBaseResponseBodyDataMultimodal {
	return s.Multimodal
}

func (s *GetKnowledgeBaseResponseBodyData) GetName() *string {
	return s.Name
}

func (s *GetKnowledgeBaseResponseBodyData) GetRegionId() *string {
	return s.RegionId
}

func (s *GetKnowledgeBaseResponseBodyData) GetSearchConfiguration() *GetKnowledgeBaseResponseBodyDataSearchConfiguration {
	return s.SearchConfiguration
}

func (s *GetKnowledgeBaseResponseBodyData) GetStatus() *string {
	return s.Status
}

func (s *GetKnowledgeBaseResponseBodyData) GetTenantId() *string {
	return s.TenantId
}

func (s *GetKnowledgeBaseResponseBodyData) GetUpdatedAt() *string {
	return s.UpdatedAt
}

func (s *GetKnowledgeBaseResponseBodyData) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *GetKnowledgeBaseResponseBodyData) SetAssetTagsEnabled(v bool) *GetKnowledgeBaseResponseBodyData {
	s.AssetTagsEnabled = &v
	return s
}

func (s *GetKnowledgeBaseResponseBodyData) SetChunkConfiguration(v *GetKnowledgeBaseResponseBodyDataChunkConfiguration) *GetKnowledgeBaseResponseBodyData {
	s.ChunkConfiguration = v
	return s
}

func (s *GetKnowledgeBaseResponseBodyData) SetConfigurationMode(v string) *GetKnowledgeBaseResponseBodyData {
	s.ConfigurationMode = &v
	return s
}

func (s *GetKnowledgeBaseResponseBodyData) SetCreatedAt(v string) *GetKnowledgeBaseResponseBodyData {
	s.CreatedAt = &v
	return s
}

func (s *GetKnowledgeBaseResponseBodyData) SetDescription(v string) *GetKnowledgeBaseResponseBodyData {
	s.Description = &v
	return s
}

func (s *GetKnowledgeBaseResponseBodyData) SetEmbeddingDimension(v int32) *GetKnowledgeBaseResponseBodyData {
	s.EmbeddingDimension = &v
	return s
}

func (s *GetKnowledgeBaseResponseBodyData) SetEmbeddingModel(v string) *GetKnowledgeBaseResponseBodyData {
	s.EmbeddingModel = &v
	return s
}

func (s *GetKnowledgeBaseResponseBodyData) SetEncryption(v *GetKnowledgeBaseResponseBodyDataEncryption) *GetKnowledgeBaseResponseBodyData {
	s.Encryption = v
	return s
}

func (s *GetKnowledgeBaseResponseBodyData) SetKnowledgeBaseId(v string) *GetKnowledgeBaseResponseBodyData {
	s.KnowledgeBaseId = &v
	return s
}

func (s *GetKnowledgeBaseResponseBodyData) SetLastError(v *GetKnowledgeBaseResponseBodyDataLastError) *GetKnowledgeBaseResponseBodyData {
	s.LastError = v
	return s
}

func (s *GetKnowledgeBaseResponseBodyData) SetMetadataSchema(v []*GetKnowledgeBaseResponseBodyDataMetadataSchema) *GetKnowledgeBaseResponseBodyData {
	s.MetadataSchema = v
	return s
}

func (s *GetKnowledgeBaseResponseBodyData) SetMultimodal(v *GetKnowledgeBaseResponseBodyDataMultimodal) *GetKnowledgeBaseResponseBodyData {
	s.Multimodal = v
	return s
}

func (s *GetKnowledgeBaseResponseBodyData) SetName(v string) *GetKnowledgeBaseResponseBodyData {
	s.Name = &v
	return s
}

func (s *GetKnowledgeBaseResponseBodyData) SetRegionId(v string) *GetKnowledgeBaseResponseBodyData {
	s.RegionId = &v
	return s
}

func (s *GetKnowledgeBaseResponseBodyData) SetSearchConfiguration(v *GetKnowledgeBaseResponseBodyDataSearchConfiguration) *GetKnowledgeBaseResponseBodyData {
	s.SearchConfiguration = v
	return s
}

func (s *GetKnowledgeBaseResponseBodyData) SetStatus(v string) *GetKnowledgeBaseResponseBodyData {
	s.Status = &v
	return s
}

func (s *GetKnowledgeBaseResponseBodyData) SetTenantId(v string) *GetKnowledgeBaseResponseBodyData {
	s.TenantId = &v
	return s
}

func (s *GetKnowledgeBaseResponseBodyData) SetUpdatedAt(v string) *GetKnowledgeBaseResponseBodyData {
	s.UpdatedAt = &v
	return s
}

func (s *GetKnowledgeBaseResponseBodyData) SetWorkspaceId(v string) *GetKnowledgeBaseResponseBodyData {
	s.WorkspaceId = &v
	return s
}

func (s *GetKnowledgeBaseResponseBodyData) Validate() error {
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

type GetKnowledgeBaseResponseBodyDataChunkConfiguration struct {
	// This parameter is required for BY_HEADING and ranges from 1 to 6. Headings at or above this level are used as boundaries. Deeper headings are retained in the body text. Overlong sections fall back to paragraphs or sentences. Documents without headings fall back to intelligent segmentation. This parameter is ignored for other strategies and validated by the backend based on the strategy.
	//
	// example:
	//
	// 2
	HeadingLevel *int32 `json:"headingLevel,omitempty" xml:"headingLevel,omitempty"`
	// The value ranges from 1 to 6000 characters. This follows the character length metric of EB, not the token count. If omitted, the server default value is used.
	//
	// example:
	//
	// 512
	MaxChunkSize *int32 `json:"maxChunkSize,omitempty" xml:"maxChunkSize,omitempty"`
	// This parameter takes effect only for BY_LENGTH. The unit is characters, and the default value is 0. A valid value must be greater than or equal to 0 and less than the valid maxChunkSize. The length after overlapping must not exceed the maximum chunk length. This parameter is ignored for other strategies and validated by the backend based on the strategy.
	//
	// example:
	//
	// 40
	OverlapSize *int32 `json:"overlapSize,omitempty" xml:"overlapSize,omitempty"`
	// The text preprocessing rules before chunking.
	PreprocessRules *GetKnowledgeBaseResponseBodyDataChunkConfigurationPreprocessRules `json:"preprocessRules,omitempty" xml:"preprocessRules,omitempty" type:"Struct"`
	// Required and non-empty when the strategy is BY_SEPARATOR. It matches the literal string as a whole without using regular expressions. It is ignored for other strategies.
	//
	// example:
	//
	// \n\n
	Separator *string `json:"separator,omitempty" xml:"separator,omitempty"`
	// Returns the saved chunking strategy. AUTO indicates automatic chunking, and BY_SEPARATOR indicates chunking by separator. BY_LENGTH and BY_HEADING are returned only for backward compatibility with historical configurations. Only AUTO and BY_SEPARATOR are accepted when you create or update a configuration in the first phase.
	//
	// This parameter is required.
	//
	// example:
	//
	// AUTO
	Strategy *string `json:"strategy,omitempty" xml:"strategy,omitempty"`
}

func (s GetKnowledgeBaseResponseBodyDataChunkConfiguration) String() string {
	return dara.Prettify(s)
}

func (s GetKnowledgeBaseResponseBodyDataChunkConfiguration) GoString() string {
	return s.String()
}

func (s *GetKnowledgeBaseResponseBodyDataChunkConfiguration) GetHeadingLevel() *int32 {
	return s.HeadingLevel
}

func (s *GetKnowledgeBaseResponseBodyDataChunkConfiguration) GetMaxChunkSize() *int32 {
	return s.MaxChunkSize
}

func (s *GetKnowledgeBaseResponseBodyDataChunkConfiguration) GetOverlapSize() *int32 {
	return s.OverlapSize
}

func (s *GetKnowledgeBaseResponseBodyDataChunkConfiguration) GetPreprocessRules() *GetKnowledgeBaseResponseBodyDataChunkConfigurationPreprocessRules {
	return s.PreprocessRules
}

func (s *GetKnowledgeBaseResponseBodyDataChunkConfiguration) GetSeparator() *string {
	return s.Separator
}

func (s *GetKnowledgeBaseResponseBodyDataChunkConfiguration) GetStrategy() *string {
	return s.Strategy
}

func (s *GetKnowledgeBaseResponseBodyDataChunkConfiguration) SetHeadingLevel(v int32) *GetKnowledgeBaseResponseBodyDataChunkConfiguration {
	s.HeadingLevel = &v
	return s
}

func (s *GetKnowledgeBaseResponseBodyDataChunkConfiguration) SetMaxChunkSize(v int32) *GetKnowledgeBaseResponseBodyDataChunkConfiguration {
	s.MaxChunkSize = &v
	return s
}

func (s *GetKnowledgeBaseResponseBodyDataChunkConfiguration) SetOverlapSize(v int32) *GetKnowledgeBaseResponseBodyDataChunkConfiguration {
	s.OverlapSize = &v
	return s
}

func (s *GetKnowledgeBaseResponseBodyDataChunkConfiguration) SetPreprocessRules(v *GetKnowledgeBaseResponseBodyDataChunkConfigurationPreprocessRules) *GetKnowledgeBaseResponseBodyDataChunkConfiguration {
	s.PreprocessRules = v
	return s
}

func (s *GetKnowledgeBaseResponseBodyDataChunkConfiguration) SetSeparator(v string) *GetKnowledgeBaseResponseBodyDataChunkConfiguration {
	s.Separator = &v
	return s
}

func (s *GetKnowledgeBaseResponseBodyDataChunkConfiguration) SetStrategy(v string) *GetKnowledgeBaseResponseBodyDataChunkConfiguration {
	s.Strategy = &v
	return s
}

func (s *GetKnowledgeBaseResponseBodyDataChunkConfiguration) Validate() error {
	if s.PreprocessRules != nil {
		if err := s.PreprocessRules.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetKnowledgeBaseResponseBodyDataChunkConfigurationPreprocessRules struct {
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

func (s GetKnowledgeBaseResponseBodyDataChunkConfigurationPreprocessRules) String() string {
	return dara.Prettify(s)
}

func (s GetKnowledgeBaseResponseBodyDataChunkConfigurationPreprocessRules) GoString() string {
	return s.String()
}

func (s *GetKnowledgeBaseResponseBodyDataChunkConfigurationPreprocessRules) GetRemoveUrlsAndEmails() *bool {
	return s.RemoveUrlsAndEmails
}

func (s *GetKnowledgeBaseResponseBodyDataChunkConfigurationPreprocessRules) GetReplaceConsecutiveWhitespace() *bool {
	return s.ReplaceConsecutiveWhitespace
}

func (s *GetKnowledgeBaseResponseBodyDataChunkConfigurationPreprocessRules) SetRemoveUrlsAndEmails(v bool) *GetKnowledgeBaseResponseBodyDataChunkConfigurationPreprocessRules {
	s.RemoveUrlsAndEmails = &v
	return s
}

func (s *GetKnowledgeBaseResponseBodyDataChunkConfigurationPreprocessRules) SetReplaceConsecutiveWhitespace(v bool) *GetKnowledgeBaseResponseBodyDataChunkConfigurationPreprocessRules {
	s.ReplaceConsecutiveWhitespace = &v
	return s
}

func (s *GetKnowledgeBaseResponseBodyDataChunkConfigurationPreprocessRules) Validate() error {
	return dara.Validate(s)
}

type GetKnowledgeBaseResponseBodyDataEncryption struct {
	// The version of the verified coverage list.
	//
	// example:
	//
	// kb-customer-envelope-index-v1
	CoverageVersion *string `json:"coverageVersion,omitempty" xml:"coverageVersion,omitempty"`
	// The key status returned by the current key probe. Valid values: AVAILABLE, ACCESS_DENIED, KEY_DISABLED, KEY_PENDING_DELETION, KEY_NOT_FOUND, and DEPENDENCY_UNAVAILABLE. If real-time probing is not performed, the value is PENDING_VERIFICATION.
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
	// NONE indicates that resource-level KMS encryption is disabled. PLATFORM_MANAGED indicates platform-managed encryption. CUSTOMER_MANAGED indicates customer-managed keys.
	//
	// example:
	//
	// CUSTOMER_MANAGED
	Mode *string `json:"mode,omitempty" xml:"mode,omitempty"`
	// Specifies whether protected processing is enabled for the resource. The key is still verified before processing.
	ProtectedProcessingEnabled *bool `json:"protectedProcessingEnabled,omitempty" xml:"protectedProcessingEnabled,omitempty"`
	// Specifies whether you can query published versions of the knowledge base through existing search endpoints. This is independent of the verification status of physical encryption for index replicas.
	ProtectedSearchEnabled *bool `json:"protectedSearchEnabled,omitempty" xml:"protectedSearchEnabled,omitempty"`
	// This field is omitted in NONE mode. UNVERIFIED indicates that the coverage is pending verification. ORIGINALS_ONLY indicates original files. ORIGINALS_AND_PROCESSING indicates original files and processed artifacts. OTS_BASE_TABLES_AND_OSS_BUCKET indicates the default encryption configuration for OTS base tables and OSS buckets.
	//
	// example:
	//
	// ORIGINALS_ONLY
	Scope *string `json:"scope,omitempty" xml:"scope,omitempty"`
}

func (s GetKnowledgeBaseResponseBodyDataEncryption) String() string {
	return dara.Prettify(s)
}

func (s GetKnowledgeBaseResponseBodyDataEncryption) GoString() string {
	return s.String()
}

func (s *GetKnowledgeBaseResponseBodyDataEncryption) GetCoverageVersion() *string {
	return s.CoverageVersion
}

func (s *GetKnowledgeBaseResponseBodyDataEncryption) GetKeyStatus() *string {
	return s.KeyStatus
}

func (s *GetKnowledgeBaseResponseBodyDataEncryption) GetMaskedKeyId() *string {
	return s.MaskedKeyId
}

func (s *GetKnowledgeBaseResponseBodyDataEncryption) GetMode() *string {
	return s.Mode
}

func (s *GetKnowledgeBaseResponseBodyDataEncryption) GetProtectedProcessingEnabled() *bool {
	return s.ProtectedProcessingEnabled
}

func (s *GetKnowledgeBaseResponseBodyDataEncryption) GetProtectedSearchEnabled() *bool {
	return s.ProtectedSearchEnabled
}

func (s *GetKnowledgeBaseResponseBodyDataEncryption) GetScope() *string {
	return s.Scope
}

func (s *GetKnowledgeBaseResponseBodyDataEncryption) SetCoverageVersion(v string) *GetKnowledgeBaseResponseBodyDataEncryption {
	s.CoverageVersion = &v
	return s
}

func (s *GetKnowledgeBaseResponseBodyDataEncryption) SetKeyStatus(v string) *GetKnowledgeBaseResponseBodyDataEncryption {
	s.KeyStatus = &v
	return s
}

func (s *GetKnowledgeBaseResponseBodyDataEncryption) SetMaskedKeyId(v string) *GetKnowledgeBaseResponseBodyDataEncryption {
	s.MaskedKeyId = &v
	return s
}

func (s *GetKnowledgeBaseResponseBodyDataEncryption) SetMode(v string) *GetKnowledgeBaseResponseBodyDataEncryption {
	s.Mode = &v
	return s
}

func (s *GetKnowledgeBaseResponseBodyDataEncryption) SetProtectedProcessingEnabled(v bool) *GetKnowledgeBaseResponseBodyDataEncryption {
	s.ProtectedProcessingEnabled = &v
	return s
}

func (s *GetKnowledgeBaseResponseBodyDataEncryption) SetProtectedSearchEnabled(v bool) *GetKnowledgeBaseResponseBodyDataEncryption {
	s.ProtectedSearchEnabled = &v
	return s
}

func (s *GetKnowledgeBaseResponseBodyDataEncryption) SetScope(v string) *GetKnowledgeBaseResponseBodyDataEncryption {
	s.Scope = &v
	return s
}

func (s *GetKnowledgeBaseResponseBodyDataEncryption) Validate() error {
	return dara.Validate(s)
}

type GetKnowledgeBaseResponseBodyDataLastError struct {
	// The stable product error code. Internal task identifiers, stacks, or storage addresses are not returned.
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

func (s GetKnowledgeBaseResponseBodyDataLastError) String() string {
	return dara.Prettify(s)
}

func (s GetKnowledgeBaseResponseBodyDataLastError) GoString() string {
	return s.String()
}

func (s *GetKnowledgeBaseResponseBodyDataLastError) GetCode() *string {
	return s.Code
}

func (s *GetKnowledgeBaseResponseBodyDataLastError) GetMessage() *string {
	return s.Message
}

func (s *GetKnowledgeBaseResponseBodyDataLastError) SetCode(v string) *GetKnowledgeBaseResponseBodyDataLastError {
	s.Code = &v
	return s
}

func (s *GetKnowledgeBaseResponseBodyDataLastError) SetMessage(v string) *GetKnowledgeBaseResponseBodyDataLastError {
	s.Message = &v
	return s
}

func (s *GetKnowledgeBaseResponseBodyDataLastError) Validate() error {
	return dara.Validate(s)
}

type GetKnowledgeBaseResponseBodyDataMetadataSchema struct {
	// The name of the metadata field for the knowledge base in the workspace. It must be unique within the same schema and cannot occupy system control fields.
	//
	// This parameter is required.
	//
	// example:
	//
	// department
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The field type. Valid values: STRING, LONG, DOUBLE, BOOLEAN, and DATETIME. Uploaded and updated string values are parsed by the backend based on this type. Nested objects are not accepted.
	//
	// This parameter is required.
	//
	// example:
	//
	// STRING
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
	// The fixed value or system variable name. The following system variables are supported: DOCUMENT_NAME, FILE_TYPE, FILE_SIZE, DOCUMENT_UPLOAD_TIME, SOURCE_TYPE, SOURCE_URI, and SOURCE_MODIFIED_TIME. In this operation, DOCUMENT_	- refers to the original asset, and the variable names are retained for EB compatibility.
	//
	// example:
	//
	// engineering
	Value *string `json:"value,omitempty" xml:"value,omitempty"`
	// The value mode. Valid values: CONSTANT indicates a constant. If the value is not empty, a fixed value is used. If no value is configured, the value is assigned during upload. SYSTEM_VARIABLE indicates that the value is generated by the system and cannot be overwritten by the customer. The value mode cannot be modified after the schema is created.
	//
	// This parameter is required.
	//
	// example:
	//
	// CONSTANT
	ValueMode *string `json:"valueMode,omitempty" xml:"valueMode,omitempty"`
}

func (s GetKnowledgeBaseResponseBodyDataMetadataSchema) String() string {
	return dara.Prettify(s)
}

func (s GetKnowledgeBaseResponseBodyDataMetadataSchema) GoString() string {
	return s.String()
}

func (s *GetKnowledgeBaseResponseBodyDataMetadataSchema) GetName() *string {
	return s.Name
}

func (s *GetKnowledgeBaseResponseBodyDataMetadataSchema) GetType() *string {
	return s.Type
}

func (s *GetKnowledgeBaseResponseBodyDataMetadataSchema) GetValue() *string {
	return s.Value
}

func (s *GetKnowledgeBaseResponseBodyDataMetadataSchema) GetValueMode() *string {
	return s.ValueMode
}

func (s *GetKnowledgeBaseResponseBodyDataMetadataSchema) SetName(v string) *GetKnowledgeBaseResponseBodyDataMetadataSchema {
	s.Name = &v
	return s
}

func (s *GetKnowledgeBaseResponseBodyDataMetadataSchema) SetType(v string) *GetKnowledgeBaseResponseBodyDataMetadataSchema {
	s.Type = &v
	return s
}

func (s *GetKnowledgeBaseResponseBodyDataMetadataSchema) SetValue(v string) *GetKnowledgeBaseResponseBodyDataMetadataSchema {
	s.Value = &v
	return s
}

func (s *GetKnowledgeBaseResponseBodyDataMetadataSchema) SetValueMode(v string) *GetKnowledgeBaseResponseBodyDataMetadataSchema {
	s.ValueMode = &v
	return s
}

func (s *GetKnowledgeBaseResponseBodyDataMetadataSchema) Validate() error {
	return dara.Validate(s)
}

type GetKnowledgeBaseResponseBodyDataMultimodal struct {
	// When multimodal is disabled, only DOCUMENT is allowed. When multimodal is enabled and this parameter is omitted or an empty array is passed, all four types (DOCUMENT, IMAGE, AUDIO, and VIDEO) are supported by default. If a non-empty array is passed, only the listed types can be uploaded, and duplicates are not allowed. Pass ["DOCUMENT"] to allow only documents, and ["IMAGE"] to allow only independent images. When multimodal is enabled and document upload is allowed, not selecting IMAGE does not affect the extraction and retrieval of embedded images in documents. This setting does not restrict query inputs. The response returns the actually allowed upload types.
	//
	// example:
	//
	// ["IMAGE","VIDEO"]
	AssetTypes []*string `json:"assetTypes,omitempty" xml:"assetTypes,omitempty" type:"Repeated"`
	// Settings can be configured only when AUDIO upload is allowed. The text embedding model is used after audio transcription. Omit the audio parameter when using the default configurations.
	Audio *GetKnowledgeBaseResponseBodyDataMultimodalAudio `json:"audio,omitempty" xml:"audio,omitempty" type:"Struct"`
	// Default value: false. Only the document body is parsed, and images in the document are not extracted separately. If set to true, the processing and retrieval of document illustrations and independent media are supported. It cannot be modified after creation.
	//
	// example:
	//
	// false
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
	// Applies to embedded images in documents and independent images. Omit the image parameter when using the default configurations.
	Image *GetKnowledgeBaseResponseBodyDataMultimodalImage `json:"image,omitempty" xml:"image,omitempty" type:"Struct"`
	// The text embedding model, dimension, and chunking configuration in custom mode. It can be omitted during creation. This field is not returned in intelligent mode.
	Text *GetKnowledgeBaseResponseBodyDataMultimodalText `json:"text,omitempty" xml:"text,omitempty" type:"Struct"`
	// Settings apply only when VIDEO uploads are allowed. Omit video to use the default configurations.
	Video *GetKnowledgeBaseResponseBodyDataMultimodalVideo `json:"video,omitempty" xml:"video,omitempty" type:"Struct"`
}

func (s GetKnowledgeBaseResponseBodyDataMultimodal) String() string {
	return dara.Prettify(s)
}

func (s GetKnowledgeBaseResponseBodyDataMultimodal) GoString() string {
	return s.String()
}

func (s *GetKnowledgeBaseResponseBodyDataMultimodal) GetAssetTypes() []*string {
	return s.AssetTypes
}

func (s *GetKnowledgeBaseResponseBodyDataMultimodal) GetAudio() *GetKnowledgeBaseResponseBodyDataMultimodalAudio {
	return s.Audio
}

func (s *GetKnowledgeBaseResponseBodyDataMultimodal) GetEnabled() *bool {
	return s.Enabled
}

func (s *GetKnowledgeBaseResponseBodyDataMultimodal) GetImage() *GetKnowledgeBaseResponseBodyDataMultimodalImage {
	return s.Image
}

func (s *GetKnowledgeBaseResponseBodyDataMultimodal) GetText() *GetKnowledgeBaseResponseBodyDataMultimodalText {
	return s.Text
}

func (s *GetKnowledgeBaseResponseBodyDataMultimodal) GetVideo() *GetKnowledgeBaseResponseBodyDataMultimodalVideo {
	return s.Video
}

func (s *GetKnowledgeBaseResponseBodyDataMultimodal) SetAssetTypes(v []*string) *GetKnowledgeBaseResponseBodyDataMultimodal {
	s.AssetTypes = v
	return s
}

func (s *GetKnowledgeBaseResponseBodyDataMultimodal) SetAudio(v *GetKnowledgeBaseResponseBodyDataMultimodalAudio) *GetKnowledgeBaseResponseBodyDataMultimodal {
	s.Audio = v
	return s
}

func (s *GetKnowledgeBaseResponseBodyDataMultimodal) SetEnabled(v bool) *GetKnowledgeBaseResponseBodyDataMultimodal {
	s.Enabled = &v
	return s
}

func (s *GetKnowledgeBaseResponseBodyDataMultimodal) SetImage(v *GetKnowledgeBaseResponseBodyDataMultimodalImage) *GetKnowledgeBaseResponseBodyDataMultimodal {
	s.Image = v
	return s
}

func (s *GetKnowledgeBaseResponseBodyDataMultimodal) SetText(v *GetKnowledgeBaseResponseBodyDataMultimodalText) *GetKnowledgeBaseResponseBodyDataMultimodal {
	s.Text = v
	return s
}

func (s *GetKnowledgeBaseResponseBodyDataMultimodal) SetVideo(v *GetKnowledgeBaseResponseBodyDataMultimodalVideo) *GetKnowledgeBaseResponseBodyDataMultimodal {
	s.Video = v
	return s
}

func (s *GetKnowledgeBaseResponseBodyDataMultimodal) Validate() error {
	if s.Audio != nil {
		if err := s.Audio.Validate(); err != nil {
			return err
		}
	}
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

type GetKnowledgeBaseResponseBodyDataMultimodalAudio struct {
	// AUTO indicates automatic slicing based on voice content. FIXED_DURATION indicates slicing by fixed duration. Default value: AUTO.
	//
	// example:
	//
	// FIXED_DURATION
	ChunkStrategy *string `json:"chunkStrategy,omitempty" xml:"chunkStrategy,omitempty"`
	// The value is an integer from 1 to 600, in seconds. This parameter is required only when chunkStrategy is set to FIXED_DURATION. Do not specify this parameter for automatic segmentation.
	//
	// example:
	//
	// 6
	SegmentSeconds *int32 `json:"segmentSeconds,omitempty" xml:"segmentSeconds,omitempty"`
}

func (s GetKnowledgeBaseResponseBodyDataMultimodalAudio) String() string {
	return dara.Prettify(s)
}

func (s GetKnowledgeBaseResponseBodyDataMultimodalAudio) GoString() string {
	return s.String()
}

func (s *GetKnowledgeBaseResponseBodyDataMultimodalAudio) GetChunkStrategy() *string {
	return s.ChunkStrategy
}

func (s *GetKnowledgeBaseResponseBodyDataMultimodalAudio) GetSegmentSeconds() *int32 {
	return s.SegmentSeconds
}

func (s *GetKnowledgeBaseResponseBodyDataMultimodalAudio) SetChunkStrategy(v string) *GetKnowledgeBaseResponseBodyDataMultimodalAudio {
	s.ChunkStrategy = &v
	return s
}

func (s *GetKnowledgeBaseResponseBodyDataMultimodalAudio) SetSegmentSeconds(v int32) *GetKnowledgeBaseResponseBodyDataMultimodalAudio {
	s.SegmentSeconds = &v
	return s
}

func (s *GetKnowledgeBaseResponseBodyDataMultimodalAudio) Validate() error {
	return dara.Validate(s)
}

type GetKnowledgeBaseResponseBodyDataMultimodalImage struct {
	// AUTO indicates automatic slicing by the system. SINGLE_IMAGE indicates one slice per image. The default value is AUTO in intelligent mode and SINGLE_IMAGE in custom mode.
	//
	// example:
	//
	// SINGLE_IMAGE
	ChunkStrategy *string `json:"chunkStrategy,omitempty" xml:"chunkStrategy,omitempty"`
	// If omitted, the value is selected by the system. Current default value: 1024. qwen3-vl-embedding supports 256, 512, 768, 1024, 1536, 2048, and 2560. qwen2.5-vl-embedding supports 512, 768, 1024, and 2048. tongyi-embedding-vision-plus supports 64, 128, 256, 512, 1024, and 1152.
	//
	// example:
	//
	// 1024
	EmbeddingDimension *int32 `json:"embeddingDimension,omitempty" xml:"embeddingDimension,omitempty"`
	// The embedding model shared by embedded images in documents and independent images. If omitted, the model is selected based on the region where the knowledge base is located. Select a model available in the current region.
	//
	// example:
	//
	// qwen3-vl-embedding
	EmbeddingModel *string `json:"embeddingModel,omitempty" xml:"embeddingModel,omitempty"`
}

func (s GetKnowledgeBaseResponseBodyDataMultimodalImage) String() string {
	return dara.Prettify(s)
}

func (s GetKnowledgeBaseResponseBodyDataMultimodalImage) GoString() string {
	return s.String()
}

func (s *GetKnowledgeBaseResponseBodyDataMultimodalImage) GetChunkStrategy() *string {
	return s.ChunkStrategy
}

func (s *GetKnowledgeBaseResponseBodyDataMultimodalImage) GetEmbeddingDimension() *int32 {
	return s.EmbeddingDimension
}

func (s *GetKnowledgeBaseResponseBodyDataMultimodalImage) GetEmbeddingModel() *string {
	return s.EmbeddingModel
}

func (s *GetKnowledgeBaseResponseBodyDataMultimodalImage) SetChunkStrategy(v string) *GetKnowledgeBaseResponseBodyDataMultimodalImage {
	s.ChunkStrategy = &v
	return s
}

func (s *GetKnowledgeBaseResponseBodyDataMultimodalImage) SetEmbeddingDimension(v int32) *GetKnowledgeBaseResponseBodyDataMultimodalImage {
	s.EmbeddingDimension = &v
	return s
}

func (s *GetKnowledgeBaseResponseBodyDataMultimodalImage) SetEmbeddingModel(v string) *GetKnowledgeBaseResponseBodyDataMultimodalImage {
	s.EmbeddingModel = &v
	return s
}

func (s *GetKnowledgeBaseResponseBodyDataMultimodalImage) Validate() error {
	return dara.Validate(s)
}

type GetKnowledgeBaseResponseBodyDataMultimodalText struct {
	// Automatic chunking is used by default. Modifications apply to newly uploaded or reprocessed documents.
	ChunkConfiguration *GetKnowledgeBaseResponseBodyDataMultimodalTextChunkConfiguration `json:"chunkConfiguration,omitempty" xml:"chunkConfiguration,omitempty" type:"Struct"`
	// Default value: 1024. text-embedding-v3 supports 64, 128, 256, 512, 768, and 1024. text-embedding-v4 supports 64, 128, 256, 512, 768, 1024, 1536, and 2048. qwen3.7-text-embedding supports 256, 512, 768, 1024, 1536, 2048, and 2560. qwen3.7-text-embedding-flash supports 256, 512, 768, and 1024. It cannot be modified after creation.
	//
	// example:
	//
	// 1024
	EmbeddingDimension *int32 `json:"embeddingDimension,omitempty" xml:"embeddingDimension,omitempty"`
	// Optional in custom mode. If omitted, the default value is text-embedding-v4. Omit this parameter in intelligent mode. It cannot be modified after creation.
	//
	// example:
	//
	// text-embedding-v4
	EmbeddingModel *string `json:"embeddingModel,omitempty" xml:"embeddingModel,omitempty"`
}

func (s GetKnowledgeBaseResponseBodyDataMultimodalText) String() string {
	return dara.Prettify(s)
}

func (s GetKnowledgeBaseResponseBodyDataMultimodalText) GoString() string {
	return s.String()
}

func (s *GetKnowledgeBaseResponseBodyDataMultimodalText) GetChunkConfiguration() *GetKnowledgeBaseResponseBodyDataMultimodalTextChunkConfiguration {
	return s.ChunkConfiguration
}

func (s *GetKnowledgeBaseResponseBodyDataMultimodalText) GetEmbeddingDimension() *int32 {
	return s.EmbeddingDimension
}

func (s *GetKnowledgeBaseResponseBodyDataMultimodalText) GetEmbeddingModel() *string {
	return s.EmbeddingModel
}

func (s *GetKnowledgeBaseResponseBodyDataMultimodalText) SetChunkConfiguration(v *GetKnowledgeBaseResponseBodyDataMultimodalTextChunkConfiguration) *GetKnowledgeBaseResponseBodyDataMultimodalText {
	s.ChunkConfiguration = v
	return s
}

func (s *GetKnowledgeBaseResponseBodyDataMultimodalText) SetEmbeddingDimension(v int32) *GetKnowledgeBaseResponseBodyDataMultimodalText {
	s.EmbeddingDimension = &v
	return s
}

func (s *GetKnowledgeBaseResponseBodyDataMultimodalText) SetEmbeddingModel(v string) *GetKnowledgeBaseResponseBodyDataMultimodalText {
	s.EmbeddingModel = &v
	return s
}

func (s *GetKnowledgeBaseResponseBodyDataMultimodalText) Validate() error {
	if s.ChunkConfiguration != nil {
		if err := s.ChunkConfiguration.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetKnowledgeBaseResponseBodyDataMultimodalTextChunkConfiguration struct {
	// Takes effect only when the strategy is BY_HEADING. The heading level ranges from 1 to 6. Headings with a level number less than or equal to this value are used as chunk boundaries.
	//
	// example:
	//
	// 2
	HeadingLevel *int32 `json:"headingLevel,omitempty" xml:"headingLevel,omitempty"`
	// The maximum number of characters in a chunk ranges from 1 to 6000. Default value: 512.
	//
	// example:
	//
	// 1024
	MaxChunkSize *int32 `json:"maxChunkSize,omitempty" xml:"maxChunkSize,omitempty"`
	// Takes effect only when the strategy is BY_LENGTH. The number of overlapping characters between adjacent chunks. The value must be greater than or equal to 0 and less than maxChunkSize. Default value: 0.
	//
	// example:
	//
	// 40
	OverlapSize *int32 `json:"overlapSize,omitempty" xml:"overlapSize,omitempty"`
	// The text preprocessing rules before chunking.
	PreprocessRules *GetKnowledgeBaseResponseBodyDataMultimodalTextChunkConfigurationPreprocessRules `json:"preprocessRules,omitempty" xml:"preprocessRules,omitempty" type:"Struct"`
	// Required and non-empty when the strategy is BY_SEPARATOR. It matches the literal string as a whole without using regular expressions. It is ignored for other strategies.
	//
	// example:
	//
	// \n\n
	Separator *string `json:"separator,omitempty" xml:"separator,omitempty"`
	// If omitted, the default value is AUTO, which indicates automatic chunking based on content. BY_SEPARATOR indicates chunking by separator.
	//
	// example:
	//
	// AUTO
	Strategy *string `json:"strategy,omitempty" xml:"strategy,omitempty"`
}

func (s GetKnowledgeBaseResponseBodyDataMultimodalTextChunkConfiguration) String() string {
	return dara.Prettify(s)
}

func (s GetKnowledgeBaseResponseBodyDataMultimodalTextChunkConfiguration) GoString() string {
	return s.String()
}

func (s *GetKnowledgeBaseResponseBodyDataMultimodalTextChunkConfiguration) GetHeadingLevel() *int32 {
	return s.HeadingLevel
}

func (s *GetKnowledgeBaseResponseBodyDataMultimodalTextChunkConfiguration) GetMaxChunkSize() *int32 {
	return s.MaxChunkSize
}

func (s *GetKnowledgeBaseResponseBodyDataMultimodalTextChunkConfiguration) GetOverlapSize() *int32 {
	return s.OverlapSize
}

func (s *GetKnowledgeBaseResponseBodyDataMultimodalTextChunkConfiguration) GetPreprocessRules() *GetKnowledgeBaseResponseBodyDataMultimodalTextChunkConfigurationPreprocessRules {
	return s.PreprocessRules
}

func (s *GetKnowledgeBaseResponseBodyDataMultimodalTextChunkConfiguration) GetSeparator() *string {
	return s.Separator
}

func (s *GetKnowledgeBaseResponseBodyDataMultimodalTextChunkConfiguration) GetStrategy() *string {
	return s.Strategy
}

func (s *GetKnowledgeBaseResponseBodyDataMultimodalTextChunkConfiguration) SetHeadingLevel(v int32) *GetKnowledgeBaseResponseBodyDataMultimodalTextChunkConfiguration {
	s.HeadingLevel = &v
	return s
}

func (s *GetKnowledgeBaseResponseBodyDataMultimodalTextChunkConfiguration) SetMaxChunkSize(v int32) *GetKnowledgeBaseResponseBodyDataMultimodalTextChunkConfiguration {
	s.MaxChunkSize = &v
	return s
}

func (s *GetKnowledgeBaseResponseBodyDataMultimodalTextChunkConfiguration) SetOverlapSize(v int32) *GetKnowledgeBaseResponseBodyDataMultimodalTextChunkConfiguration {
	s.OverlapSize = &v
	return s
}

func (s *GetKnowledgeBaseResponseBodyDataMultimodalTextChunkConfiguration) SetPreprocessRules(v *GetKnowledgeBaseResponseBodyDataMultimodalTextChunkConfigurationPreprocessRules) *GetKnowledgeBaseResponseBodyDataMultimodalTextChunkConfiguration {
	s.PreprocessRules = v
	return s
}

func (s *GetKnowledgeBaseResponseBodyDataMultimodalTextChunkConfiguration) SetSeparator(v string) *GetKnowledgeBaseResponseBodyDataMultimodalTextChunkConfiguration {
	s.Separator = &v
	return s
}

func (s *GetKnowledgeBaseResponseBodyDataMultimodalTextChunkConfiguration) SetStrategy(v string) *GetKnowledgeBaseResponseBodyDataMultimodalTextChunkConfiguration {
	s.Strategy = &v
	return s
}

func (s *GetKnowledgeBaseResponseBodyDataMultimodalTextChunkConfiguration) Validate() error {
	if s.PreprocessRules != nil {
		if err := s.PreprocessRules.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetKnowledgeBaseResponseBodyDataMultimodalTextChunkConfigurationPreprocessRules struct {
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

func (s GetKnowledgeBaseResponseBodyDataMultimodalTextChunkConfigurationPreprocessRules) String() string {
	return dara.Prettify(s)
}

func (s GetKnowledgeBaseResponseBodyDataMultimodalTextChunkConfigurationPreprocessRules) GoString() string {
	return s.String()
}

func (s *GetKnowledgeBaseResponseBodyDataMultimodalTextChunkConfigurationPreprocessRules) GetRemoveUrlsAndEmails() *bool {
	return s.RemoveUrlsAndEmails
}

func (s *GetKnowledgeBaseResponseBodyDataMultimodalTextChunkConfigurationPreprocessRules) GetReplaceConsecutiveWhitespace() *bool {
	return s.ReplaceConsecutiveWhitespace
}

func (s *GetKnowledgeBaseResponseBodyDataMultimodalTextChunkConfigurationPreprocessRules) SetRemoveUrlsAndEmails(v bool) *GetKnowledgeBaseResponseBodyDataMultimodalTextChunkConfigurationPreprocessRules {
	s.RemoveUrlsAndEmails = &v
	return s
}

func (s *GetKnowledgeBaseResponseBodyDataMultimodalTextChunkConfigurationPreprocessRules) SetReplaceConsecutiveWhitespace(v bool) *GetKnowledgeBaseResponseBodyDataMultimodalTextChunkConfigurationPreprocessRules {
	s.ReplaceConsecutiveWhitespace = &v
	return s
}

func (s *GetKnowledgeBaseResponseBodyDataMultimodalTextChunkConfigurationPreprocessRules) Validate() error {
	return dara.Validate(s)
}

type GetKnowledgeBaseResponseBodyDataMultimodalVideo struct {
	// Default value: AUTO. Segments the video automatically based on its content. If explicitly set to FIXED_DURATION, the video is segmented by a fixed duration, and the last segment retains the remaining duration.
	//
	// example:
	//
	// AUTO
	ChunkStrategy *string `json:"chunkStrategy,omitempty" xml:"chunkStrategy,omitempty"`
	// If omitted, the value is selected by the system. Current default value: 1024. qwen3-vl-embedding supports 256, 512, 768, 1024, 1536, 2048, and 2560. qwen2.5-vl-embedding supports 512, 768, 1024, and 2048. tongyi-embedding-vision-plus supports 64, 128, 256, 512, 1024, and 1152.
	//
	// example:
	//
	// 1024
	EmbeddingDimension *int32 `json:"embeddingDimension,omitempty" xml:"embeddingDimension,omitempty"`
	// The embedding model used for video segment frames. If omitted, the model is selected based on the region of the knowledge base. Select a model available in the current region.
	//
	// example:
	//
	// qwen3-vl-embedding
	EmbeddingModel *string `json:"embeddingModel,omitempty" xml:"embeddingModel,omitempty"`
	// This parameter is required only when chunkStrategy is set to FIXED_DURATION. The value is an integer from 1 to 600, in seconds. Do not specify this parameter for automatic segmentation.
	//
	// example:
	//
	// 6
	SegmentSeconds *int32 `json:"segmentSeconds,omitempty" xml:"segmentSeconds,omitempty"`
}

func (s GetKnowledgeBaseResponseBodyDataMultimodalVideo) String() string {
	return dara.Prettify(s)
}

func (s GetKnowledgeBaseResponseBodyDataMultimodalVideo) GoString() string {
	return s.String()
}

func (s *GetKnowledgeBaseResponseBodyDataMultimodalVideo) GetChunkStrategy() *string {
	return s.ChunkStrategy
}

func (s *GetKnowledgeBaseResponseBodyDataMultimodalVideo) GetEmbeddingDimension() *int32 {
	return s.EmbeddingDimension
}

func (s *GetKnowledgeBaseResponseBodyDataMultimodalVideo) GetEmbeddingModel() *string {
	return s.EmbeddingModel
}

func (s *GetKnowledgeBaseResponseBodyDataMultimodalVideo) GetSegmentSeconds() *int32 {
	return s.SegmentSeconds
}

func (s *GetKnowledgeBaseResponseBodyDataMultimodalVideo) SetChunkStrategy(v string) *GetKnowledgeBaseResponseBodyDataMultimodalVideo {
	s.ChunkStrategy = &v
	return s
}

func (s *GetKnowledgeBaseResponseBodyDataMultimodalVideo) SetEmbeddingDimension(v int32) *GetKnowledgeBaseResponseBodyDataMultimodalVideo {
	s.EmbeddingDimension = &v
	return s
}

func (s *GetKnowledgeBaseResponseBodyDataMultimodalVideo) SetEmbeddingModel(v string) *GetKnowledgeBaseResponseBodyDataMultimodalVideo {
	s.EmbeddingModel = &v
	return s
}

func (s *GetKnowledgeBaseResponseBodyDataMultimodalVideo) SetSegmentSeconds(v int32) *GetKnowledgeBaseResponseBodyDataMultimodalVideo {
	s.SegmentSeconds = &v
	return s
}

func (s *GetKnowledgeBaseResponseBodyDataMultimodalVideo) Validate() error {
	return dara.Validate(s)
}

type GetKnowledgeBaseResponseBodyDataSearchConfiguration struct {
	// KEYWORD indicates keyword retrieve, VECTOR indicates AISearch retrieve, and HYBRID indicates hybrid retrieve. The request configuration takes precedence over the knowledge base configuration. If neither is configured, HYBRID is used.
	//
	// example:
	//
	// HYBRID
	Mode *string `json:"mode,omitempty" xml:"mode,omitempty"`
	// RRF indicates reciprocal rank fusion, and WEIGHTED indicates weighted normalization fusion. This parameter takes effect only for HYBRID. The system default is RRF.
	//
	// example:
	//
	// RRF
	RankAlgorithm *string `json:"rankAlgorithm,omitempty" xml:"rankAlgorithm,omitempty"`
	// Applies to all three search modes. If explicitly specified in the request, this configuration is overridden. If neither is configured, the value is false.
	//
	// example:
	//
	// false
	RerankEnabled *bool `json:"rerankEnabled,omitempty" xml:"rerankEnabled,omitempty"`
	// Supports qwen3-rerank, qwen3.7-text-rerank, gte-rerank-v2, and qwen3-vl-rerank. The request configuration takes precedence over this configuration. If neither is configured, qwen3-rerank is used.
	//
	// example:
	//
	// qwen3-rerank
	RerankModel *string `json:"rerankModel,omitempty" xml:"rerankModel,omitempty"`
	// The k parameter for RRF. The system default is 60. The value must be greater than 0.
	//
	// example:
	//
	// 60
	RrfK *int32 `json:"rrfK,omitempty" xml:"rrfK,omitempty"`
	// A maximum of 100 results are returned. The request configuration takes precedence over the knowledge base configuration. If neither is configured, 10 is used. The actual number of results may be less than this value after permission and published version filtering.
	//
	// example:
	//
	// 20
	TopK *int32 `json:"topK,omitempty" xml:"topK,omitempty"`
	// The vector branch weight for WEIGHTED. The system default is 0.7. The keyword branch weight is 1 minus this value.
	//
	// example:
	//
	// 0.7
	VectorWeight *float64 `json:"vectorWeight,omitempty" xml:"vectorWeight,omitempty"`
}

func (s GetKnowledgeBaseResponseBodyDataSearchConfiguration) String() string {
	return dara.Prettify(s)
}

func (s GetKnowledgeBaseResponseBodyDataSearchConfiguration) GoString() string {
	return s.String()
}

func (s *GetKnowledgeBaseResponseBodyDataSearchConfiguration) GetMode() *string {
	return s.Mode
}

func (s *GetKnowledgeBaseResponseBodyDataSearchConfiguration) GetRankAlgorithm() *string {
	return s.RankAlgorithm
}

func (s *GetKnowledgeBaseResponseBodyDataSearchConfiguration) GetRerankEnabled() *bool {
	return s.RerankEnabled
}

func (s *GetKnowledgeBaseResponseBodyDataSearchConfiguration) GetRerankModel() *string {
	return s.RerankModel
}

func (s *GetKnowledgeBaseResponseBodyDataSearchConfiguration) GetRrfK() *int32 {
	return s.RrfK
}

func (s *GetKnowledgeBaseResponseBodyDataSearchConfiguration) GetTopK() *int32 {
	return s.TopK
}

func (s *GetKnowledgeBaseResponseBodyDataSearchConfiguration) GetVectorWeight() *float64 {
	return s.VectorWeight
}

func (s *GetKnowledgeBaseResponseBodyDataSearchConfiguration) SetMode(v string) *GetKnowledgeBaseResponseBodyDataSearchConfiguration {
	s.Mode = &v
	return s
}

func (s *GetKnowledgeBaseResponseBodyDataSearchConfiguration) SetRankAlgorithm(v string) *GetKnowledgeBaseResponseBodyDataSearchConfiguration {
	s.RankAlgorithm = &v
	return s
}

func (s *GetKnowledgeBaseResponseBodyDataSearchConfiguration) SetRerankEnabled(v bool) *GetKnowledgeBaseResponseBodyDataSearchConfiguration {
	s.RerankEnabled = &v
	return s
}

func (s *GetKnowledgeBaseResponseBodyDataSearchConfiguration) SetRerankModel(v string) *GetKnowledgeBaseResponseBodyDataSearchConfiguration {
	s.RerankModel = &v
	return s
}

func (s *GetKnowledgeBaseResponseBodyDataSearchConfiguration) SetRrfK(v int32) *GetKnowledgeBaseResponseBodyDataSearchConfiguration {
	s.RrfK = &v
	return s
}

func (s *GetKnowledgeBaseResponseBodyDataSearchConfiguration) SetTopK(v int32) *GetKnowledgeBaseResponseBodyDataSearchConfiguration {
	s.TopK = &v
	return s
}

func (s *GetKnowledgeBaseResponseBodyDataSearchConfiguration) SetVectorWeight(v float64) *GetKnowledgeBaseResponseBodyDataSearchConfiguration {
	s.VectorWeight = &v
	return s
}

func (s *GetKnowledgeBaseResponseBodyDataSearchConfiguration) Validate() error {
	return dara.Validate(s)
}

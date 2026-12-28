// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateKnowledgeBaseResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *UpdateKnowledgeBaseResponseBody
	GetCode() *string
	SetData(v *UpdateKnowledgeBaseResponseBodyData) *UpdateKnowledgeBaseResponseBody
	GetData() *UpdateKnowledgeBaseResponseBodyData
	SetHttpStatusCode(v int32) *UpdateKnowledgeBaseResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *UpdateKnowledgeBaseResponseBody
	GetMessage() *string
	SetRequestId(v string) *UpdateKnowledgeBaseResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *UpdateKnowledgeBaseResponseBody
	GetSuccess() *bool
}

type UpdateKnowledgeBaseResponseBody struct {
	// The stable result code.
	//
	// example:
	//
	// SUCCESS
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The updated knowledge base details.
	Data *UpdateKnowledgeBaseResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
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

func (s UpdateKnowledgeBaseResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateKnowledgeBaseResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateKnowledgeBaseResponseBody) GetCode() *string {
	return s.Code
}

func (s *UpdateKnowledgeBaseResponseBody) GetData() *UpdateKnowledgeBaseResponseBodyData {
	return s.Data
}

func (s *UpdateKnowledgeBaseResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *UpdateKnowledgeBaseResponseBody) GetMessage() *string {
	return s.Message
}

func (s *UpdateKnowledgeBaseResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpdateKnowledgeBaseResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *UpdateKnowledgeBaseResponseBody) SetCode(v string) *UpdateKnowledgeBaseResponseBody {
	s.Code = &v
	return s
}

func (s *UpdateKnowledgeBaseResponseBody) SetData(v *UpdateKnowledgeBaseResponseBodyData) *UpdateKnowledgeBaseResponseBody {
	s.Data = v
	return s
}

func (s *UpdateKnowledgeBaseResponseBody) SetHttpStatusCode(v int32) *UpdateKnowledgeBaseResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *UpdateKnowledgeBaseResponseBody) SetMessage(v string) *UpdateKnowledgeBaseResponseBody {
	s.Message = &v
	return s
}

func (s *UpdateKnowledgeBaseResponseBody) SetRequestId(v string) *UpdateKnowledgeBaseResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpdateKnowledgeBaseResponseBody) SetSuccess(v bool) *UpdateKnowledgeBaseResponseBody {
	s.Success = &v
	return s
}

func (s *UpdateKnowledgeBaseResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateKnowledgeBaseResponseBodyData struct {
	// Indicates whether asset tags can be configured and used for filtering through the tags parameter of SearchKnowledgeBase.
	//
	// example:
	//
	// true
	AssetTagsEnabled *bool `json:"assetTagsEnabled,omitempty" xml:"assetTagsEnabled,omitempty"`
	// Deprecated
	//
	// The valid configuration with parsed default values. Affects only subsequently newly uploaded or explicitly reprocessed assets.
	ChunkConfiguration *UpdateKnowledgeBaseResponseBodyDataChunkConfiguration `json:"chunkConfiguration,omitempty" xml:"chunkConfiguration,omitempty" type:"Struct"`
	// The configuration mode selected during creation. AUTO indicates intelligent configuration, and CUSTOM indicates custom configuration. The mode cannot be switched after creation.
	//
	// example:
	//
	// AUTO
	ConfigurationMode *string `json:"configurationMode,omitempty" xml:"configurationMode,omitempty"`
	// The creation time in ISO 8601 format in UTC.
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
	// The encryption configuration of the knowledge base. To query the real-time key status, call GetKnowledgeBase.
	Encryption *UpdateKnowledgeBaseResponseBodyDataEncryption `json:"encryption,omitempty" xml:"encryption,omitempty" type:"Struct"`
	// The stable knowledge base ID generated by the platform. It is persistently bound to the tenantId and workspaceId. Queries and modifications must verify all three identifiers simultaneously. Access based solely on the ID is not allowed.
	//
	// example:
	//
	// kb-001
	KnowledgeBaseId *string `json:"knowledgeBaseId,omitempty" xml:"knowledgeBaseId,omitempty"`
	// The masked error summary returned when a lifecycle operation fails.
	//
	// if can be null:
	// true
	LastError *UpdateKnowledgeBaseResponseBodyDataLastError `json:"lastError,omitempty" xml:"lastError,omitempty" type:"Struct"`
	// The metadata field definition. It is determined upon creation and cannot be modified afterwards. It includes constant or system variable configurations.
	MetadataSchema []*UpdateKnowledgeBaseResponseBodyDataMetadataSchema `json:"metadataSchema,omitempty" xml:"metadataSchema,omitempty" type:"Repeated"`
	// In intelligent mode, only the multimodal switch enabled and the actually allowed file types assetTypes are returned. In custom mode, text configurations are returned through multimodal.text, and enabled image, audio, and video configurations are returned. When creating a knowledge base, if any of embeddingModel, embeddingDimension, or chunkConfiguration is passed at the top level, the response also returns these three items at the top level. Updates do not change the return location.
	Multimodal *UpdateKnowledgeBaseResponseBodyDataMultimodal `json:"multimodal,omitempty" xml:"multimodal,omitempty" type:"Struct"`
	// The display name of the knowledge base.
	//
	// example:
	//
	// product-docs
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The region where the knowledge base resides. This is consistent with the workspace to which it belongs and is maintained by the server.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"regionId,omitempty" xml:"regionId,omitempty"`
	// The effective search configuration with resolved platform default values. This configuration can be overridden by a single search request.
	SearchConfiguration *UpdateKnowledgeBaseResponseBodyDataSearchConfiguration `json:"searchConfiguration,omitempty" xml:"searchConfiguration,omitempty" type:"Struct"`
	// You can call the GetKnowledgeBase and ListKnowledgeBases operations to query the creation progress. Creating indicates that the knowledge base is being created. Active indicates that the knowledge base is created. CreateFailed indicates that the creation failed. The deletion acceptance response may return Deleting, DeleteFailed, or Deleted. After a deletion request is accepted, GetKnowledgeBase returns that the resource does not exist, ListKnowledgeBases no longer displays the resource, and the system continues to clean up the resource in the background. For the cause of a creation failure, see lastError.
	//
	// example:
	//
	// Active
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The read-only tenant ownership. It is parsed by Magic based on the trusted gateway call identity and bound during creation. It is consistent with the tenant of the workspace to which the resource belongs. Client-specified or modified values are not accepted.
	//
	// example:
	//
	// 1234567890123456
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
	// The creation time in ISO 8601 format in UTC.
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

func (s UpdateKnowledgeBaseResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s UpdateKnowledgeBaseResponseBodyData) GoString() string {
	return s.String()
}

func (s *UpdateKnowledgeBaseResponseBodyData) GetAssetTagsEnabled() *bool {
	return s.AssetTagsEnabled
}

func (s *UpdateKnowledgeBaseResponseBodyData) GetChunkConfiguration() *UpdateKnowledgeBaseResponseBodyDataChunkConfiguration {
	return s.ChunkConfiguration
}

func (s *UpdateKnowledgeBaseResponseBodyData) GetConfigurationMode() *string {
	return s.ConfigurationMode
}

func (s *UpdateKnowledgeBaseResponseBodyData) GetCreatedAt() *string {
	return s.CreatedAt
}

func (s *UpdateKnowledgeBaseResponseBodyData) GetDescription() *string {
	return s.Description
}

func (s *UpdateKnowledgeBaseResponseBodyData) GetEmbeddingDimension() *int32 {
	return s.EmbeddingDimension
}

func (s *UpdateKnowledgeBaseResponseBodyData) GetEmbeddingModel() *string {
	return s.EmbeddingModel
}

func (s *UpdateKnowledgeBaseResponseBodyData) GetEncryption() *UpdateKnowledgeBaseResponseBodyDataEncryption {
	return s.Encryption
}

func (s *UpdateKnowledgeBaseResponseBodyData) GetKnowledgeBaseId() *string {
	return s.KnowledgeBaseId
}

func (s *UpdateKnowledgeBaseResponseBodyData) GetLastError() *UpdateKnowledgeBaseResponseBodyDataLastError {
	return s.LastError
}

func (s *UpdateKnowledgeBaseResponseBodyData) GetMetadataSchema() []*UpdateKnowledgeBaseResponseBodyDataMetadataSchema {
	return s.MetadataSchema
}

func (s *UpdateKnowledgeBaseResponseBodyData) GetMultimodal() *UpdateKnowledgeBaseResponseBodyDataMultimodal {
	return s.Multimodal
}

func (s *UpdateKnowledgeBaseResponseBodyData) GetName() *string {
	return s.Name
}

func (s *UpdateKnowledgeBaseResponseBodyData) GetRegionId() *string {
	return s.RegionId
}

func (s *UpdateKnowledgeBaseResponseBodyData) GetSearchConfiguration() *UpdateKnowledgeBaseResponseBodyDataSearchConfiguration {
	return s.SearchConfiguration
}

func (s *UpdateKnowledgeBaseResponseBodyData) GetStatus() *string {
	return s.Status
}

func (s *UpdateKnowledgeBaseResponseBodyData) GetTenantId() *string {
	return s.TenantId
}

func (s *UpdateKnowledgeBaseResponseBodyData) GetUpdatedAt() *string {
	return s.UpdatedAt
}

func (s *UpdateKnowledgeBaseResponseBodyData) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *UpdateKnowledgeBaseResponseBodyData) SetAssetTagsEnabled(v bool) *UpdateKnowledgeBaseResponseBodyData {
	s.AssetTagsEnabled = &v
	return s
}

func (s *UpdateKnowledgeBaseResponseBodyData) SetChunkConfiguration(v *UpdateKnowledgeBaseResponseBodyDataChunkConfiguration) *UpdateKnowledgeBaseResponseBodyData {
	s.ChunkConfiguration = v
	return s
}

func (s *UpdateKnowledgeBaseResponseBodyData) SetConfigurationMode(v string) *UpdateKnowledgeBaseResponseBodyData {
	s.ConfigurationMode = &v
	return s
}

func (s *UpdateKnowledgeBaseResponseBodyData) SetCreatedAt(v string) *UpdateKnowledgeBaseResponseBodyData {
	s.CreatedAt = &v
	return s
}

func (s *UpdateKnowledgeBaseResponseBodyData) SetDescription(v string) *UpdateKnowledgeBaseResponseBodyData {
	s.Description = &v
	return s
}

func (s *UpdateKnowledgeBaseResponseBodyData) SetEmbeddingDimension(v int32) *UpdateKnowledgeBaseResponseBodyData {
	s.EmbeddingDimension = &v
	return s
}

func (s *UpdateKnowledgeBaseResponseBodyData) SetEmbeddingModel(v string) *UpdateKnowledgeBaseResponseBodyData {
	s.EmbeddingModel = &v
	return s
}

func (s *UpdateKnowledgeBaseResponseBodyData) SetEncryption(v *UpdateKnowledgeBaseResponseBodyDataEncryption) *UpdateKnowledgeBaseResponseBodyData {
	s.Encryption = v
	return s
}

func (s *UpdateKnowledgeBaseResponseBodyData) SetKnowledgeBaseId(v string) *UpdateKnowledgeBaseResponseBodyData {
	s.KnowledgeBaseId = &v
	return s
}

func (s *UpdateKnowledgeBaseResponseBodyData) SetLastError(v *UpdateKnowledgeBaseResponseBodyDataLastError) *UpdateKnowledgeBaseResponseBodyData {
	s.LastError = v
	return s
}

func (s *UpdateKnowledgeBaseResponseBodyData) SetMetadataSchema(v []*UpdateKnowledgeBaseResponseBodyDataMetadataSchema) *UpdateKnowledgeBaseResponseBodyData {
	s.MetadataSchema = v
	return s
}

func (s *UpdateKnowledgeBaseResponseBodyData) SetMultimodal(v *UpdateKnowledgeBaseResponseBodyDataMultimodal) *UpdateKnowledgeBaseResponseBodyData {
	s.Multimodal = v
	return s
}

func (s *UpdateKnowledgeBaseResponseBodyData) SetName(v string) *UpdateKnowledgeBaseResponseBodyData {
	s.Name = &v
	return s
}

func (s *UpdateKnowledgeBaseResponseBodyData) SetRegionId(v string) *UpdateKnowledgeBaseResponseBodyData {
	s.RegionId = &v
	return s
}

func (s *UpdateKnowledgeBaseResponseBodyData) SetSearchConfiguration(v *UpdateKnowledgeBaseResponseBodyDataSearchConfiguration) *UpdateKnowledgeBaseResponseBodyData {
	s.SearchConfiguration = v
	return s
}

func (s *UpdateKnowledgeBaseResponseBodyData) SetStatus(v string) *UpdateKnowledgeBaseResponseBodyData {
	s.Status = &v
	return s
}

func (s *UpdateKnowledgeBaseResponseBodyData) SetTenantId(v string) *UpdateKnowledgeBaseResponseBodyData {
	s.TenantId = &v
	return s
}

func (s *UpdateKnowledgeBaseResponseBodyData) SetUpdatedAt(v string) *UpdateKnowledgeBaseResponseBodyData {
	s.UpdatedAt = &v
	return s
}

func (s *UpdateKnowledgeBaseResponseBodyData) SetWorkspaceId(v string) *UpdateKnowledgeBaseResponseBodyData {
	s.WorkspaceId = &v
	return s
}

func (s *UpdateKnowledgeBaseResponseBodyData) Validate() error {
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

type UpdateKnowledgeBaseResponseBodyDataChunkConfiguration struct {
	// Required under BY_HEADING, with a range of 1 to 6. Headings at or above this level serve as boundaries. Deeper headings are retained in the body text. Overlong sections fall back to paragraph or sentence chunking. Documents without headings fall back to intelligent chunking. Ignored for other strategies and validated by the backend according to the strategy.
	//
	// example:
	//
	// 2
	HeadingLevel *int32 `json:"headingLevel,omitempty" xml:"headingLevel,omitempty"`
	// Ranges from 1 to 6000 characters, following the character length metric of EB, not the token count. If omitted, the server-side default value is used.
	//
	// example:
	//
	// 512
	MaxChunkSize *int32 `json:"maxChunkSize,omitempty" xml:"maxChunkSize,omitempty"`
	// Applicable only to BY_LENGTH, in characters, with a default of 0. The valid value must be greater than or equal to 0 and less than the valid maxChunkSize, ensuring the total length after overlapping does not exceed the maximum chunk size. Ignored for other strategies and validated by the backend according to the strategy.
	//
	// example:
	//
	// 40
	OverlapSize *int32 `json:"overlapSize,omitempty" xml:"overlapSize,omitempty"`
	// The text preprocessing rules applied before chunking.
	PreprocessRules *UpdateKnowledgeBaseResponseBodyDataChunkConfigurationPreprocessRules `json:"preprocessRules,omitempty" xml:"preprocessRules,omitempty" type:"Struct"`
	// Required and non-empty under BY_SEPARATOR. Matches the literal string as a whole without using regular expressions. Ignored for other strategies.
	//
	// example:
	//
	// \n\n
	Separator *string `json:"separator,omitempty" xml:"separator,omitempty"`
	// Returns the saved chunking strategy. AUTO indicates automatic chunking, and BY_SEPARATOR indicates chunking by separator. BY_LENGTH and BY_HEADING are returned only for backward compatibility with historical configurations. Only AUTO and BY_SEPARATOR are accepted in phase 1 when creating or updating configurations.
	//
	// This parameter is required.
	//
	// example:
	//
	// AUTO
	Strategy *string `json:"strategy,omitempty" xml:"strategy,omitempty"`
}

func (s UpdateKnowledgeBaseResponseBodyDataChunkConfiguration) String() string {
	return dara.Prettify(s)
}

func (s UpdateKnowledgeBaseResponseBodyDataChunkConfiguration) GoString() string {
	return s.String()
}

func (s *UpdateKnowledgeBaseResponseBodyDataChunkConfiguration) GetHeadingLevel() *int32 {
	return s.HeadingLevel
}

func (s *UpdateKnowledgeBaseResponseBodyDataChunkConfiguration) GetMaxChunkSize() *int32 {
	return s.MaxChunkSize
}

func (s *UpdateKnowledgeBaseResponseBodyDataChunkConfiguration) GetOverlapSize() *int32 {
	return s.OverlapSize
}

func (s *UpdateKnowledgeBaseResponseBodyDataChunkConfiguration) GetPreprocessRules() *UpdateKnowledgeBaseResponseBodyDataChunkConfigurationPreprocessRules {
	return s.PreprocessRules
}

func (s *UpdateKnowledgeBaseResponseBodyDataChunkConfiguration) GetSeparator() *string {
	return s.Separator
}

func (s *UpdateKnowledgeBaseResponseBodyDataChunkConfiguration) GetStrategy() *string {
	return s.Strategy
}

func (s *UpdateKnowledgeBaseResponseBodyDataChunkConfiguration) SetHeadingLevel(v int32) *UpdateKnowledgeBaseResponseBodyDataChunkConfiguration {
	s.HeadingLevel = &v
	return s
}

func (s *UpdateKnowledgeBaseResponseBodyDataChunkConfiguration) SetMaxChunkSize(v int32) *UpdateKnowledgeBaseResponseBodyDataChunkConfiguration {
	s.MaxChunkSize = &v
	return s
}

func (s *UpdateKnowledgeBaseResponseBodyDataChunkConfiguration) SetOverlapSize(v int32) *UpdateKnowledgeBaseResponseBodyDataChunkConfiguration {
	s.OverlapSize = &v
	return s
}

func (s *UpdateKnowledgeBaseResponseBodyDataChunkConfiguration) SetPreprocessRules(v *UpdateKnowledgeBaseResponseBodyDataChunkConfigurationPreprocessRules) *UpdateKnowledgeBaseResponseBodyDataChunkConfiguration {
	s.PreprocessRules = v
	return s
}

func (s *UpdateKnowledgeBaseResponseBodyDataChunkConfiguration) SetSeparator(v string) *UpdateKnowledgeBaseResponseBodyDataChunkConfiguration {
	s.Separator = &v
	return s
}

func (s *UpdateKnowledgeBaseResponseBodyDataChunkConfiguration) SetStrategy(v string) *UpdateKnowledgeBaseResponseBodyDataChunkConfiguration {
	s.Strategy = &v
	return s
}

func (s *UpdateKnowledgeBaseResponseBodyDataChunkConfiguration) Validate() error {
	if s.PreprocessRules != nil {
		if err := s.PreprocessRules.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateKnowledgeBaseResponseBodyDataChunkConfigurationPreprocessRules struct {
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

func (s UpdateKnowledgeBaseResponseBodyDataChunkConfigurationPreprocessRules) String() string {
	return dara.Prettify(s)
}

func (s UpdateKnowledgeBaseResponseBodyDataChunkConfigurationPreprocessRules) GoString() string {
	return s.String()
}

func (s *UpdateKnowledgeBaseResponseBodyDataChunkConfigurationPreprocessRules) GetRemoveUrlsAndEmails() *bool {
	return s.RemoveUrlsAndEmails
}

func (s *UpdateKnowledgeBaseResponseBodyDataChunkConfigurationPreprocessRules) GetReplaceConsecutiveWhitespace() *bool {
	return s.ReplaceConsecutiveWhitespace
}

func (s *UpdateKnowledgeBaseResponseBodyDataChunkConfigurationPreprocessRules) SetRemoveUrlsAndEmails(v bool) *UpdateKnowledgeBaseResponseBodyDataChunkConfigurationPreprocessRules {
	s.RemoveUrlsAndEmails = &v
	return s
}

func (s *UpdateKnowledgeBaseResponseBodyDataChunkConfigurationPreprocessRules) SetReplaceConsecutiveWhitespace(v bool) *UpdateKnowledgeBaseResponseBodyDataChunkConfigurationPreprocessRules {
	s.ReplaceConsecutiveWhitespace = &v
	return s
}

func (s *UpdateKnowledgeBaseResponseBodyDataChunkConfigurationPreprocessRules) Validate() error {
	return dara.Validate(s)
}

type UpdateKnowledgeBaseResponseBodyDataEncryption struct {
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
	// The masked key ID returned for identification purposes only.
	//
	// example:
	//
	// ****b1c2d3
	MaskedKeyId *string `json:"maskedKeyId,omitempty" xml:"maskedKeyId,omitempty"`
	// Valid values: NONE indicates that resource-level KMS encryption is disabled, PLATFORM_MANAGED indicates platform-managed encryption, and CUSTOMER_MANAGED indicates customer-managed keys.
	//
	// example:
	//
	// CUSTOMER_MANAGED
	Mode *string `json:"mode,omitempty" xml:"mode,omitempty"`
	// Indicates whether protected processing is enabled for the resource. The key is still verified before processing.
	ProtectedProcessingEnabled *bool `json:"protectedProcessingEnabled,omitempty" xml:"protectedProcessingEnabled,omitempty"`
	// Indicates whether you can query the published version of the knowledge base through the existing search endpoint. This is independent of the verification status of the physical encryption of the index replica.
	ProtectedSearchEnabled *bool `json:"protectedSearchEnabled,omitempty" xml:"protectedSearchEnabled,omitempty"`
	// This field is omitted in NONE mode. Valid values: UNVERIFIED indicates that the coverage is pending verification, ORIGINALS_ONLY indicates original files, ORIGINALS_AND_PROCESSING indicates original files and processed artifacts, and OTS_BASE_TABLES_AND_OSS_BUCKET indicates the default encryption configuration for OTS base tables and OSS buckets.
	//
	// example:
	//
	// ORIGINALS_ONLY
	Scope *string `json:"scope,omitempty" xml:"scope,omitempty"`
}

func (s UpdateKnowledgeBaseResponseBodyDataEncryption) String() string {
	return dara.Prettify(s)
}

func (s UpdateKnowledgeBaseResponseBodyDataEncryption) GoString() string {
	return s.String()
}

func (s *UpdateKnowledgeBaseResponseBodyDataEncryption) GetCoverageVersion() *string {
	return s.CoverageVersion
}

func (s *UpdateKnowledgeBaseResponseBodyDataEncryption) GetKeyStatus() *string {
	return s.KeyStatus
}

func (s *UpdateKnowledgeBaseResponseBodyDataEncryption) GetMaskedKeyId() *string {
	return s.MaskedKeyId
}

func (s *UpdateKnowledgeBaseResponseBodyDataEncryption) GetMode() *string {
	return s.Mode
}

func (s *UpdateKnowledgeBaseResponseBodyDataEncryption) GetProtectedProcessingEnabled() *bool {
	return s.ProtectedProcessingEnabled
}

func (s *UpdateKnowledgeBaseResponseBodyDataEncryption) GetProtectedSearchEnabled() *bool {
	return s.ProtectedSearchEnabled
}

func (s *UpdateKnowledgeBaseResponseBodyDataEncryption) GetScope() *string {
	return s.Scope
}

func (s *UpdateKnowledgeBaseResponseBodyDataEncryption) SetCoverageVersion(v string) *UpdateKnowledgeBaseResponseBodyDataEncryption {
	s.CoverageVersion = &v
	return s
}

func (s *UpdateKnowledgeBaseResponseBodyDataEncryption) SetKeyStatus(v string) *UpdateKnowledgeBaseResponseBodyDataEncryption {
	s.KeyStatus = &v
	return s
}

func (s *UpdateKnowledgeBaseResponseBodyDataEncryption) SetMaskedKeyId(v string) *UpdateKnowledgeBaseResponseBodyDataEncryption {
	s.MaskedKeyId = &v
	return s
}

func (s *UpdateKnowledgeBaseResponseBodyDataEncryption) SetMode(v string) *UpdateKnowledgeBaseResponseBodyDataEncryption {
	s.Mode = &v
	return s
}

func (s *UpdateKnowledgeBaseResponseBodyDataEncryption) SetProtectedProcessingEnabled(v bool) *UpdateKnowledgeBaseResponseBodyDataEncryption {
	s.ProtectedProcessingEnabled = &v
	return s
}

func (s *UpdateKnowledgeBaseResponseBodyDataEncryption) SetProtectedSearchEnabled(v bool) *UpdateKnowledgeBaseResponseBodyDataEncryption {
	s.ProtectedSearchEnabled = &v
	return s
}

func (s *UpdateKnowledgeBaseResponseBodyDataEncryption) SetScope(v string) *UpdateKnowledgeBaseResponseBodyDataEncryption {
	s.Scope = &v
	return s
}

func (s *UpdateKnowledgeBaseResponseBodyDataEncryption) Validate() error {
	return dara.Validate(s)
}

type UpdateKnowledgeBaseResponseBodyDataLastError struct {
	// The stable product error code. Internal task identifiers, stacks, or storage addresses are not returned.
	//
	// example:
	//
	// ProcessingFailed
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The masked error summary that can be displayed to users.
	//
	// example:
	//
	// File parsing failed
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
}

func (s UpdateKnowledgeBaseResponseBodyDataLastError) String() string {
	return dara.Prettify(s)
}

func (s UpdateKnowledgeBaseResponseBodyDataLastError) GoString() string {
	return s.String()
}

func (s *UpdateKnowledgeBaseResponseBodyDataLastError) GetCode() *string {
	return s.Code
}

func (s *UpdateKnowledgeBaseResponseBodyDataLastError) GetMessage() *string {
	return s.Message
}

func (s *UpdateKnowledgeBaseResponseBodyDataLastError) SetCode(v string) *UpdateKnowledgeBaseResponseBodyDataLastError {
	s.Code = &v
	return s
}

func (s *UpdateKnowledgeBaseResponseBodyDataLastError) SetMessage(v string) *UpdateKnowledgeBaseResponseBodyDataLastError {
	s.Message = &v
	return s
}

func (s *UpdateKnowledgeBaseResponseBodyDataLastError) Validate() error {
	return dara.Validate(s)
}

type UpdateKnowledgeBaseResponseBodyDataMetadataSchema struct {
	// The name of the metadata field for the knowledge base within the workspace. It must be unique within the same schema and cannot occupy system control fields.
	//
	// This parameter is required.
	//
	// example:
	//
	// department
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The type of the field. Valid values: STRING, LONG, DOUBLE, BOOLEAN, and DATETIME. Uploaded and updated string values are parsed by the backend based on this type. Nested objects are not accepted.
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
	// The value mode. Valid values: CONSTANT and SYSTEM_VARIABLE. CONSTANT indicates a constant. If the value is not empty, a fixed value is used. If no value is configured, the value is assigned during upload. SYSTEM_VARIABLE indicates that the value is generated by the system and cannot be overwritten. The value mode cannot be modified after the schema is created.
	//
	// This parameter is required.
	//
	// example:
	//
	// CONSTANT
	ValueMode *string `json:"valueMode,omitempty" xml:"valueMode,omitempty"`
}

func (s UpdateKnowledgeBaseResponseBodyDataMetadataSchema) String() string {
	return dara.Prettify(s)
}

func (s UpdateKnowledgeBaseResponseBodyDataMetadataSchema) GoString() string {
	return s.String()
}

func (s *UpdateKnowledgeBaseResponseBodyDataMetadataSchema) GetName() *string {
	return s.Name
}

func (s *UpdateKnowledgeBaseResponseBodyDataMetadataSchema) GetType() *string {
	return s.Type
}

func (s *UpdateKnowledgeBaseResponseBodyDataMetadataSchema) GetValue() *string {
	return s.Value
}

func (s *UpdateKnowledgeBaseResponseBodyDataMetadataSchema) GetValueMode() *string {
	return s.ValueMode
}

func (s *UpdateKnowledgeBaseResponseBodyDataMetadataSchema) SetName(v string) *UpdateKnowledgeBaseResponseBodyDataMetadataSchema {
	s.Name = &v
	return s
}

func (s *UpdateKnowledgeBaseResponseBodyDataMetadataSchema) SetType(v string) *UpdateKnowledgeBaseResponseBodyDataMetadataSchema {
	s.Type = &v
	return s
}

func (s *UpdateKnowledgeBaseResponseBodyDataMetadataSchema) SetValue(v string) *UpdateKnowledgeBaseResponseBodyDataMetadataSchema {
	s.Value = &v
	return s
}

func (s *UpdateKnowledgeBaseResponseBodyDataMetadataSchema) SetValueMode(v string) *UpdateKnowledgeBaseResponseBodyDataMetadataSchema {
	s.ValueMode = &v
	return s
}

func (s *UpdateKnowledgeBaseResponseBodyDataMetadataSchema) Validate() error {
	return dara.Validate(s)
}

type UpdateKnowledgeBaseResponseBodyDataMultimodal struct {
	// When multimodal is disabled, only DOCUMENT is allowed. When multimodal is enabled and this parameter is omitted or an empty array is passed, all four types (DOCUMENT, IMAGE, AUDIO, and VIDEO) are supported by default. If a non-empty array is passed, only the listed types can be uploaded, and duplicates are not allowed. Pass ["DOCUMENT"] to allow only documents, or ["IMAGE"] to allow only independent images. When multimodal is enabled and document upload is allowed, not selecting IMAGE does not affect the extraction and retrieval of embedded images in documents. This setting does not restrict query inputs. The response returns the actually allowed upload types.
	//
	// example:
	//
	// ["IMAGE","VIDEO"]
	AssetTypes []*string `json:"assetTypes,omitempty" xml:"assetTypes,omitempty" type:"Repeated"`
	// Settings can be configured only when AUDIO upload is allowed. The text embedding model is used after audio transcription. Omit audio when using the default configurations.
	Audio *UpdateKnowledgeBaseResponseBodyDataMultimodalAudio `json:"audio,omitempty" xml:"audio,omitempty" type:"Struct"`
	// Default value: false. Only the document body is parsed, and images in the document are not extracted separately. If set to true, the processing and retrieval of document illustrations and independent media are supported. It cannot be modified after creation.
	//
	// example:
	//
	// false
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
	// Applies to embedded images in documents and independent images. Omit image when using the default configurations.
	Image *UpdateKnowledgeBaseResponseBodyDataMultimodalImage `json:"image,omitempty" xml:"image,omitempty" type:"Struct"`
	// The text embedding model, dimension, and chunking configuration in custom mode. It can be omitted during creation. This field is not returned in intelligent mode.
	Text *UpdateKnowledgeBaseResponseBodyDataMultimodalText `json:"text,omitempty" xml:"text,omitempty" type:"Struct"`
	// Settings are available only when VIDEO uploads are allowed. Omit video when using the default configurations.
	Video *UpdateKnowledgeBaseResponseBodyDataMultimodalVideo `json:"video,omitempty" xml:"video,omitempty" type:"Struct"`
}

func (s UpdateKnowledgeBaseResponseBodyDataMultimodal) String() string {
	return dara.Prettify(s)
}

func (s UpdateKnowledgeBaseResponseBodyDataMultimodal) GoString() string {
	return s.String()
}

func (s *UpdateKnowledgeBaseResponseBodyDataMultimodal) GetAssetTypes() []*string {
	return s.AssetTypes
}

func (s *UpdateKnowledgeBaseResponseBodyDataMultimodal) GetAudio() *UpdateKnowledgeBaseResponseBodyDataMultimodalAudio {
	return s.Audio
}

func (s *UpdateKnowledgeBaseResponseBodyDataMultimodal) GetEnabled() *bool {
	return s.Enabled
}

func (s *UpdateKnowledgeBaseResponseBodyDataMultimodal) GetImage() *UpdateKnowledgeBaseResponseBodyDataMultimodalImage {
	return s.Image
}

func (s *UpdateKnowledgeBaseResponseBodyDataMultimodal) GetText() *UpdateKnowledgeBaseResponseBodyDataMultimodalText {
	return s.Text
}

func (s *UpdateKnowledgeBaseResponseBodyDataMultimodal) GetVideo() *UpdateKnowledgeBaseResponseBodyDataMultimodalVideo {
	return s.Video
}

func (s *UpdateKnowledgeBaseResponseBodyDataMultimodal) SetAssetTypes(v []*string) *UpdateKnowledgeBaseResponseBodyDataMultimodal {
	s.AssetTypes = v
	return s
}

func (s *UpdateKnowledgeBaseResponseBodyDataMultimodal) SetAudio(v *UpdateKnowledgeBaseResponseBodyDataMultimodalAudio) *UpdateKnowledgeBaseResponseBodyDataMultimodal {
	s.Audio = v
	return s
}

func (s *UpdateKnowledgeBaseResponseBodyDataMultimodal) SetEnabled(v bool) *UpdateKnowledgeBaseResponseBodyDataMultimodal {
	s.Enabled = &v
	return s
}

func (s *UpdateKnowledgeBaseResponseBodyDataMultimodal) SetImage(v *UpdateKnowledgeBaseResponseBodyDataMultimodalImage) *UpdateKnowledgeBaseResponseBodyDataMultimodal {
	s.Image = v
	return s
}

func (s *UpdateKnowledgeBaseResponseBodyDataMultimodal) SetText(v *UpdateKnowledgeBaseResponseBodyDataMultimodalText) *UpdateKnowledgeBaseResponseBodyDataMultimodal {
	s.Text = v
	return s
}

func (s *UpdateKnowledgeBaseResponseBodyDataMultimodal) SetVideo(v *UpdateKnowledgeBaseResponseBodyDataMultimodalVideo) *UpdateKnowledgeBaseResponseBodyDataMultimodal {
	s.Video = v
	return s
}

func (s *UpdateKnowledgeBaseResponseBodyDataMultimodal) Validate() error {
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

type UpdateKnowledgeBaseResponseBodyDataMultimodalAudio struct {
	// AUTO indicates automatic slicing based on voice content. FIXED_DURATION indicates slicing by fixed duration. Default value: AUTO.
	//
	// example:
	//
	// FIXED_DURATION
	ChunkStrategy *string `json:"chunkStrategy,omitempty" xml:"chunkStrategy,omitempty"`
	// Valid values: an integer from 1 to 600. Unit: seconds. This parameter is required only when chunkStrategy is set to FIXED_DURATION. Do not specify this parameter for automatic chunking.
	//
	// example:
	//
	// 6
	SegmentSeconds *int32 `json:"segmentSeconds,omitempty" xml:"segmentSeconds,omitempty"`
}

func (s UpdateKnowledgeBaseResponseBodyDataMultimodalAudio) String() string {
	return dara.Prettify(s)
}

func (s UpdateKnowledgeBaseResponseBodyDataMultimodalAudio) GoString() string {
	return s.String()
}

func (s *UpdateKnowledgeBaseResponseBodyDataMultimodalAudio) GetChunkStrategy() *string {
	return s.ChunkStrategy
}

func (s *UpdateKnowledgeBaseResponseBodyDataMultimodalAudio) GetSegmentSeconds() *int32 {
	return s.SegmentSeconds
}

func (s *UpdateKnowledgeBaseResponseBodyDataMultimodalAudio) SetChunkStrategy(v string) *UpdateKnowledgeBaseResponseBodyDataMultimodalAudio {
	s.ChunkStrategy = &v
	return s
}

func (s *UpdateKnowledgeBaseResponseBodyDataMultimodalAudio) SetSegmentSeconds(v int32) *UpdateKnowledgeBaseResponseBodyDataMultimodalAudio {
	s.SegmentSeconds = &v
	return s
}

func (s *UpdateKnowledgeBaseResponseBodyDataMultimodalAudio) Validate() error {
	return dara.Validate(s)
}

type UpdateKnowledgeBaseResponseBodyDataMultimodalImage struct {
	// AUTO indicates automatic slicing by the system. SINGLE_IMAGE indicates one slice per image. The default value is AUTO in intelligent mode and SINGLE_IMAGE in custom mode.
	//
	// example:
	//
	// SINGLE_IMAGE
	ChunkStrategy *string `json:"chunkStrategy,omitempty" xml:"chunkStrategy,omitempty"`
	// If omitted, the value is selected by the system. The current default value is 1024. qwen3-vl-embedding supports 256, 512, 768, 1024, 1536, 2048, and 2560. qwen2.5-vl-embedding supports 512, 768, 1024, and 2048. tongyi-embedding-vision-plus supports 64, 128, 256, 512, 1024, and 1152.
	//
	// example:
	//
	// 1024
	EmbeddingDimension *int32 `json:"embeddingDimension,omitempty" xml:"embeddingDimension,omitempty"`
	// The vector model shared by embedded images in documents and independent images. If omitted, the model is selected based on the region where the knowledge base is located. Select a model available in the current region.
	//
	// example:
	//
	// qwen3-vl-embedding
	EmbeddingModel *string `json:"embeddingModel,omitempty" xml:"embeddingModel,omitempty"`
}

func (s UpdateKnowledgeBaseResponseBodyDataMultimodalImage) String() string {
	return dara.Prettify(s)
}

func (s UpdateKnowledgeBaseResponseBodyDataMultimodalImage) GoString() string {
	return s.String()
}

func (s *UpdateKnowledgeBaseResponseBodyDataMultimodalImage) GetChunkStrategy() *string {
	return s.ChunkStrategy
}

func (s *UpdateKnowledgeBaseResponseBodyDataMultimodalImage) GetEmbeddingDimension() *int32 {
	return s.EmbeddingDimension
}

func (s *UpdateKnowledgeBaseResponseBodyDataMultimodalImage) GetEmbeddingModel() *string {
	return s.EmbeddingModel
}

func (s *UpdateKnowledgeBaseResponseBodyDataMultimodalImage) SetChunkStrategy(v string) *UpdateKnowledgeBaseResponseBodyDataMultimodalImage {
	s.ChunkStrategy = &v
	return s
}

func (s *UpdateKnowledgeBaseResponseBodyDataMultimodalImage) SetEmbeddingDimension(v int32) *UpdateKnowledgeBaseResponseBodyDataMultimodalImage {
	s.EmbeddingDimension = &v
	return s
}

func (s *UpdateKnowledgeBaseResponseBodyDataMultimodalImage) SetEmbeddingModel(v string) *UpdateKnowledgeBaseResponseBodyDataMultimodalImage {
	s.EmbeddingModel = &v
	return s
}

func (s *UpdateKnowledgeBaseResponseBodyDataMultimodalImage) Validate() error {
	return dara.Validate(s)
}

type UpdateKnowledgeBaseResponseBodyDataMultimodalText struct {
	// Automatic chunking is used by default. Modifications apply to newly uploaded or reprocessed documents.
	ChunkConfiguration *UpdateKnowledgeBaseResponseBodyDataMultimodalTextChunkConfiguration `json:"chunkConfiguration,omitempty" xml:"chunkConfiguration,omitempty" type:"Struct"`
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

func (s UpdateKnowledgeBaseResponseBodyDataMultimodalText) String() string {
	return dara.Prettify(s)
}

func (s UpdateKnowledgeBaseResponseBodyDataMultimodalText) GoString() string {
	return s.String()
}

func (s *UpdateKnowledgeBaseResponseBodyDataMultimodalText) GetChunkConfiguration() *UpdateKnowledgeBaseResponseBodyDataMultimodalTextChunkConfiguration {
	return s.ChunkConfiguration
}

func (s *UpdateKnowledgeBaseResponseBodyDataMultimodalText) GetEmbeddingDimension() *int32 {
	return s.EmbeddingDimension
}

func (s *UpdateKnowledgeBaseResponseBodyDataMultimodalText) GetEmbeddingModel() *string {
	return s.EmbeddingModel
}

func (s *UpdateKnowledgeBaseResponseBodyDataMultimodalText) SetChunkConfiguration(v *UpdateKnowledgeBaseResponseBodyDataMultimodalTextChunkConfiguration) *UpdateKnowledgeBaseResponseBodyDataMultimodalText {
	s.ChunkConfiguration = v
	return s
}

func (s *UpdateKnowledgeBaseResponseBodyDataMultimodalText) SetEmbeddingDimension(v int32) *UpdateKnowledgeBaseResponseBodyDataMultimodalText {
	s.EmbeddingDimension = &v
	return s
}

func (s *UpdateKnowledgeBaseResponseBodyDataMultimodalText) SetEmbeddingModel(v string) *UpdateKnowledgeBaseResponseBodyDataMultimodalText {
	s.EmbeddingModel = &v
	return s
}

func (s *UpdateKnowledgeBaseResponseBodyDataMultimodalText) Validate() error {
	if s.ChunkConfiguration != nil {
		if err := s.ChunkConfiguration.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateKnowledgeBaseResponseBodyDataMultimodalTextChunkConfiguration struct {
	// Applicable only to BY_HEADING. The heading level ranges from 1 to 6. Headings with a level number less than or equal to this value serve as chunk boundaries.
	//
	// example:
	//
	// 2
	HeadingLevel *int32 `json:"headingLevel,omitempty" xml:"headingLevel,omitempty"`
	// The maximum number of characters per chunk ranges from 1 to 6000, with a default of 512.
	//
	// example:
	//
	// 1024
	MaxChunkSize *int32 `json:"maxChunkSize,omitempty" xml:"maxChunkSize,omitempty"`
	// Applicable only to BY_LENGTH. The number of overlapping characters between adjacent chunks. The value must be greater than or equal to 0 and less than maxChunkSize. Defaults to 0.
	//
	// example:
	//
	// 40
	OverlapSize *int32 `json:"overlapSize,omitempty" xml:"overlapSize,omitempty"`
	// The text preprocessing rules applied before chunking.
	PreprocessRules *UpdateKnowledgeBaseResponseBodyDataMultimodalTextChunkConfigurationPreprocessRules `json:"preprocessRules,omitempty" xml:"preprocessRules,omitempty" type:"Struct"`
	// Required and non-empty under BY_SEPARATOR. Matches the literal string as a whole without using regular expressions. Ignored for other strategies.
	//
	// example:
	//
	// \n\n
	Separator *string `json:"separator,omitempty" xml:"separator,omitempty"`
	// Defaults to AUTO if omitted, which chunks content automatically. BY_SEPARATOR indicates chunking by separator.
	//
	// example:
	//
	// AUTO
	Strategy *string `json:"strategy,omitempty" xml:"strategy,omitempty"`
}

func (s UpdateKnowledgeBaseResponseBodyDataMultimodalTextChunkConfiguration) String() string {
	return dara.Prettify(s)
}

func (s UpdateKnowledgeBaseResponseBodyDataMultimodalTextChunkConfiguration) GoString() string {
	return s.String()
}

func (s *UpdateKnowledgeBaseResponseBodyDataMultimodalTextChunkConfiguration) GetHeadingLevel() *int32 {
	return s.HeadingLevel
}

func (s *UpdateKnowledgeBaseResponseBodyDataMultimodalTextChunkConfiguration) GetMaxChunkSize() *int32 {
	return s.MaxChunkSize
}

func (s *UpdateKnowledgeBaseResponseBodyDataMultimodalTextChunkConfiguration) GetOverlapSize() *int32 {
	return s.OverlapSize
}

func (s *UpdateKnowledgeBaseResponseBodyDataMultimodalTextChunkConfiguration) GetPreprocessRules() *UpdateKnowledgeBaseResponseBodyDataMultimodalTextChunkConfigurationPreprocessRules {
	return s.PreprocessRules
}

func (s *UpdateKnowledgeBaseResponseBodyDataMultimodalTextChunkConfiguration) GetSeparator() *string {
	return s.Separator
}

func (s *UpdateKnowledgeBaseResponseBodyDataMultimodalTextChunkConfiguration) GetStrategy() *string {
	return s.Strategy
}

func (s *UpdateKnowledgeBaseResponseBodyDataMultimodalTextChunkConfiguration) SetHeadingLevel(v int32) *UpdateKnowledgeBaseResponseBodyDataMultimodalTextChunkConfiguration {
	s.HeadingLevel = &v
	return s
}

func (s *UpdateKnowledgeBaseResponseBodyDataMultimodalTextChunkConfiguration) SetMaxChunkSize(v int32) *UpdateKnowledgeBaseResponseBodyDataMultimodalTextChunkConfiguration {
	s.MaxChunkSize = &v
	return s
}

func (s *UpdateKnowledgeBaseResponseBodyDataMultimodalTextChunkConfiguration) SetOverlapSize(v int32) *UpdateKnowledgeBaseResponseBodyDataMultimodalTextChunkConfiguration {
	s.OverlapSize = &v
	return s
}

func (s *UpdateKnowledgeBaseResponseBodyDataMultimodalTextChunkConfiguration) SetPreprocessRules(v *UpdateKnowledgeBaseResponseBodyDataMultimodalTextChunkConfigurationPreprocessRules) *UpdateKnowledgeBaseResponseBodyDataMultimodalTextChunkConfiguration {
	s.PreprocessRules = v
	return s
}

func (s *UpdateKnowledgeBaseResponseBodyDataMultimodalTextChunkConfiguration) SetSeparator(v string) *UpdateKnowledgeBaseResponseBodyDataMultimodalTextChunkConfiguration {
	s.Separator = &v
	return s
}

func (s *UpdateKnowledgeBaseResponseBodyDataMultimodalTextChunkConfiguration) SetStrategy(v string) *UpdateKnowledgeBaseResponseBodyDataMultimodalTextChunkConfiguration {
	s.Strategy = &v
	return s
}

func (s *UpdateKnowledgeBaseResponseBodyDataMultimodalTextChunkConfiguration) Validate() error {
	if s.PreprocessRules != nil {
		if err := s.PreprocessRules.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateKnowledgeBaseResponseBodyDataMultimodalTextChunkConfigurationPreprocessRules struct {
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

func (s UpdateKnowledgeBaseResponseBodyDataMultimodalTextChunkConfigurationPreprocessRules) String() string {
	return dara.Prettify(s)
}

func (s UpdateKnowledgeBaseResponseBodyDataMultimodalTextChunkConfigurationPreprocessRules) GoString() string {
	return s.String()
}

func (s *UpdateKnowledgeBaseResponseBodyDataMultimodalTextChunkConfigurationPreprocessRules) GetRemoveUrlsAndEmails() *bool {
	return s.RemoveUrlsAndEmails
}

func (s *UpdateKnowledgeBaseResponseBodyDataMultimodalTextChunkConfigurationPreprocessRules) GetReplaceConsecutiveWhitespace() *bool {
	return s.ReplaceConsecutiveWhitespace
}

func (s *UpdateKnowledgeBaseResponseBodyDataMultimodalTextChunkConfigurationPreprocessRules) SetRemoveUrlsAndEmails(v bool) *UpdateKnowledgeBaseResponseBodyDataMultimodalTextChunkConfigurationPreprocessRules {
	s.RemoveUrlsAndEmails = &v
	return s
}

func (s *UpdateKnowledgeBaseResponseBodyDataMultimodalTextChunkConfigurationPreprocessRules) SetReplaceConsecutiveWhitespace(v bool) *UpdateKnowledgeBaseResponseBodyDataMultimodalTextChunkConfigurationPreprocessRules {
	s.ReplaceConsecutiveWhitespace = &v
	return s
}

func (s *UpdateKnowledgeBaseResponseBodyDataMultimodalTextChunkConfigurationPreprocessRules) Validate() error {
	return dara.Validate(s)
}

type UpdateKnowledgeBaseResponseBodyDataMultimodalVideo struct {
	// Default value: AUTO, which automatically chunks the video based on its content. If you explicitly specify FIXED_DURATION, the video is chunked by a fixed duration, and the last chunk retains the remaining duration.
	//
	// example:
	//
	// AUTO
	ChunkStrategy *string `json:"chunkStrategy,omitempty" xml:"chunkStrategy,omitempty"`
	// If omitted, the value is selected by the system. The current default value is 1024. qwen3-vl-embedding supports 256, 512, 768, 1024, 1536, 2048, and 2560. qwen2.5-vl-embedding supports 512, 768, 1024, and 2048. tongyi-embedding-vision-plus supports 64, 128, 256, 512, 1024, and 1152.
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
	// This parameter is required only when chunkStrategy is set to FIXED_DURATION. Valid values: an integer from 1 to 600. Unit: seconds. Do not specify this parameter for automatic chunking.
	//
	// example:
	//
	// 6
	SegmentSeconds *int32 `json:"segmentSeconds,omitempty" xml:"segmentSeconds,omitempty"`
}

func (s UpdateKnowledgeBaseResponseBodyDataMultimodalVideo) String() string {
	return dara.Prettify(s)
}

func (s UpdateKnowledgeBaseResponseBodyDataMultimodalVideo) GoString() string {
	return s.String()
}

func (s *UpdateKnowledgeBaseResponseBodyDataMultimodalVideo) GetChunkStrategy() *string {
	return s.ChunkStrategy
}

func (s *UpdateKnowledgeBaseResponseBodyDataMultimodalVideo) GetEmbeddingDimension() *int32 {
	return s.EmbeddingDimension
}

func (s *UpdateKnowledgeBaseResponseBodyDataMultimodalVideo) GetEmbeddingModel() *string {
	return s.EmbeddingModel
}

func (s *UpdateKnowledgeBaseResponseBodyDataMultimodalVideo) GetSegmentSeconds() *int32 {
	return s.SegmentSeconds
}

func (s *UpdateKnowledgeBaseResponseBodyDataMultimodalVideo) SetChunkStrategy(v string) *UpdateKnowledgeBaseResponseBodyDataMultimodalVideo {
	s.ChunkStrategy = &v
	return s
}

func (s *UpdateKnowledgeBaseResponseBodyDataMultimodalVideo) SetEmbeddingDimension(v int32) *UpdateKnowledgeBaseResponseBodyDataMultimodalVideo {
	s.EmbeddingDimension = &v
	return s
}

func (s *UpdateKnowledgeBaseResponseBodyDataMultimodalVideo) SetEmbeddingModel(v string) *UpdateKnowledgeBaseResponseBodyDataMultimodalVideo {
	s.EmbeddingModel = &v
	return s
}

func (s *UpdateKnowledgeBaseResponseBodyDataMultimodalVideo) SetSegmentSeconds(v int32) *UpdateKnowledgeBaseResponseBodyDataMultimodalVideo {
	s.SegmentSeconds = &v
	return s
}

func (s *UpdateKnowledgeBaseResponseBodyDataMultimodalVideo) Validate() error {
	return dara.Validate(s)
}

type UpdateKnowledgeBaseResponseBodyDataSearchConfiguration struct {
	// Valid values: KEYWORD for keyword retrieve, VECTOR for AISearch, and HYBRID for hybrid retrieve. The request configuration takes precedence over the knowledge base configuration. If neither is configured, HYBRID is used.
	//
	// example:
	//
	// HYBRID
	Mode *string `json:"mode,omitempty" xml:"mode,omitempty"`
	// The rank fusion algorithm. RRF indicates reciprocal rank fusion, and WEIGHTED indicates weighted normalization fusion. This parameter takes effect only in HYBRID mode. The default value is RRF.
	//
	// example:
	//
	// RRF
	RankAlgorithm *string `json:"rankAlgorithm,omitempty" xml:"rankAlgorithm,omitempty"`
	// Specifies whether to enable reranking by default. This parameter applies to all three search modes. If explicitly specified in the request, it overrides this configuration. If neither is configured, the default value is false.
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
	// The default number of results to return. A maximum of 100 results can be returned. The request parameter takes precedence over the knowledge base configuration. If neither is configured, 10 is used. The actual number of results may be less than this value after filtering by permissions and published versions.
	//
	// example:
	//
	// 20
	TopK *int32 `json:"topK,omitempty" xml:"topK,omitempty"`
	// The vector path weight for WEIGHTED fusion. The default value is 0.7. The keyword path weight is 1 minus this value.
	//
	// example:
	//
	// 0.7
	VectorWeight *float64 `json:"vectorWeight,omitempty" xml:"vectorWeight,omitempty"`
}

func (s UpdateKnowledgeBaseResponseBodyDataSearchConfiguration) String() string {
	return dara.Prettify(s)
}

func (s UpdateKnowledgeBaseResponseBodyDataSearchConfiguration) GoString() string {
	return s.String()
}

func (s *UpdateKnowledgeBaseResponseBodyDataSearchConfiguration) GetMode() *string {
	return s.Mode
}

func (s *UpdateKnowledgeBaseResponseBodyDataSearchConfiguration) GetRankAlgorithm() *string {
	return s.RankAlgorithm
}

func (s *UpdateKnowledgeBaseResponseBodyDataSearchConfiguration) GetRerankEnabled() *bool {
	return s.RerankEnabled
}

func (s *UpdateKnowledgeBaseResponseBodyDataSearchConfiguration) GetRerankModel() *string {
	return s.RerankModel
}

func (s *UpdateKnowledgeBaseResponseBodyDataSearchConfiguration) GetRrfK() *int32 {
	return s.RrfK
}

func (s *UpdateKnowledgeBaseResponseBodyDataSearchConfiguration) GetTopK() *int32 {
	return s.TopK
}

func (s *UpdateKnowledgeBaseResponseBodyDataSearchConfiguration) GetVectorWeight() *float64 {
	return s.VectorWeight
}

func (s *UpdateKnowledgeBaseResponseBodyDataSearchConfiguration) SetMode(v string) *UpdateKnowledgeBaseResponseBodyDataSearchConfiguration {
	s.Mode = &v
	return s
}

func (s *UpdateKnowledgeBaseResponseBodyDataSearchConfiguration) SetRankAlgorithm(v string) *UpdateKnowledgeBaseResponseBodyDataSearchConfiguration {
	s.RankAlgorithm = &v
	return s
}

func (s *UpdateKnowledgeBaseResponseBodyDataSearchConfiguration) SetRerankEnabled(v bool) *UpdateKnowledgeBaseResponseBodyDataSearchConfiguration {
	s.RerankEnabled = &v
	return s
}

func (s *UpdateKnowledgeBaseResponseBodyDataSearchConfiguration) SetRerankModel(v string) *UpdateKnowledgeBaseResponseBodyDataSearchConfiguration {
	s.RerankModel = &v
	return s
}

func (s *UpdateKnowledgeBaseResponseBodyDataSearchConfiguration) SetRrfK(v int32) *UpdateKnowledgeBaseResponseBodyDataSearchConfiguration {
	s.RrfK = &v
	return s
}

func (s *UpdateKnowledgeBaseResponseBodyDataSearchConfiguration) SetTopK(v int32) *UpdateKnowledgeBaseResponseBodyDataSearchConfiguration {
	s.TopK = &v
	return s
}

func (s *UpdateKnowledgeBaseResponseBodyDataSearchConfiguration) SetVectorWeight(v float64) *UpdateKnowledgeBaseResponseBodyDataSearchConfiguration {
	s.VectorWeight = &v
	return s
}

func (s *UpdateKnowledgeBaseResponseBodyDataSearchConfiguration) Validate() error {
	return dara.Validate(s)
}

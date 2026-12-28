// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListKnowledgeBasesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *ListKnowledgeBasesResponseBody
	GetCode() *string
	SetHttpStatusCode(v int32) *ListKnowledgeBasesResponseBody
	GetHttpStatusCode() *int32
	SetItems(v []*ListKnowledgeBasesResponseBodyItems) *ListKnowledgeBasesResponseBody
	GetItems() []*ListKnowledgeBasesResponseBodyItems
	SetMaxResults(v int32) *ListKnowledgeBasesResponseBody
	GetMaxResults() *int32
	SetMessage(v string) *ListKnowledgeBasesResponseBody
	GetMessage() *string
	SetNextToken(v string) *ListKnowledgeBasesResponseBody
	GetNextToken() *string
	SetRequestId(v string) *ListKnowledgeBasesResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *ListKnowledgeBasesResponseBody
	GetSuccess() *bool
	SetTotalCount(v int64) *ListKnowledgeBasesResponseBody
	GetTotalCount() *int64
}

type ListKnowledgeBasesResponseBody struct {
	// The stable result code.
	//
	// example:
	//
	// SUCCESS
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The actual HTTP status code.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"httpStatusCode,omitempty" xml:"httpStatusCode,omitempty"`
	// The list of knowledge bases returned on the current page.
	Items []*ListKnowledgeBasesResponseBodyItems `json:"items,omitempty" xml:"items,omitempty" type:"Repeated"`
	// The page size used for the current request.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The description of the data masking result.
	//
	// example:
	//
	// success
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// The token used to retrieve the next page of results. Pass the nextToken value from the previous response as is to continue pagination. An empty value indicates the end of pagination.
	//
	// example:
	//
	// eyJvZmZzZXQiOjIwfQ==
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	// The request tracking ID.
	//
	// example:
	//
	// 01A00000-0000-0000-0000-000000000001
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// Indicates whether the request is successful.
	Success *bool `json:"success,omitempty" xml:"success,omitempty"`
	// The total number of knowledge bases in the current workspace. Pagination ends when nextToken is empty.
	//
	// example:
	//
	// 1
	TotalCount *int64 `json:"totalCount,omitempty" xml:"totalCount,omitempty"`
}

func (s ListKnowledgeBasesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListKnowledgeBasesResponseBody) GoString() string {
	return s.String()
}

func (s *ListKnowledgeBasesResponseBody) GetCode() *string {
	return s.Code
}

func (s *ListKnowledgeBasesResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *ListKnowledgeBasesResponseBody) GetItems() []*ListKnowledgeBasesResponseBodyItems {
	return s.Items
}

func (s *ListKnowledgeBasesResponseBody) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListKnowledgeBasesResponseBody) GetMessage() *string {
	return s.Message
}

func (s *ListKnowledgeBasesResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *ListKnowledgeBasesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListKnowledgeBasesResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *ListKnowledgeBasesResponseBody) GetTotalCount() *int64 {
	return s.TotalCount
}

func (s *ListKnowledgeBasesResponseBody) SetCode(v string) *ListKnowledgeBasesResponseBody {
	s.Code = &v
	return s
}

func (s *ListKnowledgeBasesResponseBody) SetHttpStatusCode(v int32) *ListKnowledgeBasesResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *ListKnowledgeBasesResponseBody) SetItems(v []*ListKnowledgeBasesResponseBodyItems) *ListKnowledgeBasesResponseBody {
	s.Items = v
	return s
}

func (s *ListKnowledgeBasesResponseBody) SetMaxResults(v int32) *ListKnowledgeBasesResponseBody {
	s.MaxResults = &v
	return s
}

func (s *ListKnowledgeBasesResponseBody) SetMessage(v string) *ListKnowledgeBasesResponseBody {
	s.Message = &v
	return s
}

func (s *ListKnowledgeBasesResponseBody) SetNextToken(v string) *ListKnowledgeBasesResponseBody {
	s.NextToken = &v
	return s
}

func (s *ListKnowledgeBasesResponseBody) SetRequestId(v string) *ListKnowledgeBasesResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListKnowledgeBasesResponseBody) SetSuccess(v bool) *ListKnowledgeBasesResponseBody {
	s.Success = &v
	return s
}

func (s *ListKnowledgeBasesResponseBody) SetTotalCount(v int64) *ListKnowledgeBasesResponseBody {
	s.TotalCount = &v
	return s
}

func (s *ListKnowledgeBasesResponseBody) Validate() error {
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

type ListKnowledgeBasesResponseBodyItems struct {
	// Specifies whether asset tags can be set and filtered by using the tags parameter of SearchKnowledgeBase.
	//
	// example:
	//
	// true
	AssetTagsEnabled *bool `json:"assetTagsEnabled,omitempty" xml:"assetTagsEnabled,omitempty"`
	// Deprecated
	//
	// The valid configuration with default values resolved. This configuration affects only subsequently uploaded or explicitly reprocessed assets.
	ChunkConfiguration *ListKnowledgeBasesResponseBodyItemsChunkConfiguration `json:"chunkConfiguration,omitempty" xml:"chunkConfiguration,omitempty" type:"Struct"`
	// The configuration mode selected during creation. AUTO indicates intelligent configuration, and CUSTOM indicates custom configuration. The mode cannot be changed after creation.
	//
	// example:
	//
	// AUTO
	ConfigurationMode *string `json:"configurationMode,omitempty" xml:"configurationMode,omitempty"`
	// The creation time in ISO 8601 UTC format.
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
	Encryption *ListKnowledgeBasesResponseBodyItemsEncryption `json:"encryption,omitempty" xml:"encryption,omitempty" type:"Struct"`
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
	LastError *ListKnowledgeBasesResponseBodyItemsLastError `json:"lastError,omitempty" xml:"lastError,omitempty" type:"Struct"`
	// The metadata schema. It is determined upon creation and cannot be modified afterwards. It includes constant or system variable configurations.
	MetadataSchema []*ListKnowledgeBasesResponseBodyItemsMetadataSchema `json:"metadataSchema,omitempty" xml:"metadataSchema,omitempty" type:"Repeated"`
	// In intelligent mode, only the multimodal switch enabled and the actually allowed file types assetTypes are returned. In custom mode, text configurations are returned through multimodal.text, and enabled image, audio, and video configurations are also returned. When creating a knowledge base, if any of embeddingModel, embeddingDimension, or chunkConfiguration is passed at the top level, the response also returns these three items at the top level. Updates do not change the return location.
	Multimodal *ListKnowledgeBasesResponseBodyItemsMultimodal `json:"multimodal,omitempty" xml:"multimodal,omitempty" type:"Struct"`
	// The display name of the knowledge base.
	//
	// example:
	//
	// product-docs
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The region where the knowledge base resides. This is consistent with the workspace to which the knowledge base belongs and is maintained by the server.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"regionId,omitempty" xml:"regionId,omitempty"`
	// The valid search configuration with platform default values resolved. This configuration can be overridden by a single search request.
	SearchConfiguration *ListKnowledgeBasesResponseBodyItemsSearchConfiguration `json:"searchConfiguration,omitempty" xml:"searchConfiguration,omitempty" type:"Struct"`
	// You can query the creation progress by using GetKnowledgeBase and ListKnowledgeBases. Creating indicates that the knowledge base is being created, Active indicates that the creation is successful, and CreateFailed indicates that the creation failed. A deletion acceptance response may return Deleting, DeleteFailed, or Deleted. After a deletion is accepted, GetKnowledgeBase returns that the resource does not exist, ListKnowledgeBases no longer displays the resource, and the system continues to clean up the resource in the background. For the cause of a creation failure, see lastError.
	//
	// example:
	//
	// Active
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The read-only tenant ownership. It is resolved by Magic based on the trusted gateway call identity and bound during creation. It matches the tenant of the associated workspace. Client-specified or modified values are not accepted.
	//
	// example:
	//
	// 1234567890123456
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
	// The creation time in ISO 8601 UTC format.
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

func (s ListKnowledgeBasesResponseBodyItems) String() string {
	return dara.Prettify(s)
}

func (s ListKnowledgeBasesResponseBodyItems) GoString() string {
	return s.String()
}

func (s *ListKnowledgeBasesResponseBodyItems) GetAssetTagsEnabled() *bool {
	return s.AssetTagsEnabled
}

func (s *ListKnowledgeBasesResponseBodyItems) GetChunkConfiguration() *ListKnowledgeBasesResponseBodyItemsChunkConfiguration {
	return s.ChunkConfiguration
}

func (s *ListKnowledgeBasesResponseBodyItems) GetConfigurationMode() *string {
	return s.ConfigurationMode
}

func (s *ListKnowledgeBasesResponseBodyItems) GetCreatedAt() *string {
	return s.CreatedAt
}

func (s *ListKnowledgeBasesResponseBodyItems) GetDescription() *string {
	return s.Description
}

func (s *ListKnowledgeBasesResponseBodyItems) GetEmbeddingDimension() *int32 {
	return s.EmbeddingDimension
}

func (s *ListKnowledgeBasesResponseBodyItems) GetEmbeddingModel() *string {
	return s.EmbeddingModel
}

func (s *ListKnowledgeBasesResponseBodyItems) GetEncryption() *ListKnowledgeBasesResponseBodyItemsEncryption {
	return s.Encryption
}

func (s *ListKnowledgeBasesResponseBodyItems) GetKnowledgeBaseId() *string {
	return s.KnowledgeBaseId
}

func (s *ListKnowledgeBasesResponseBodyItems) GetLastError() *ListKnowledgeBasesResponseBodyItemsLastError {
	return s.LastError
}

func (s *ListKnowledgeBasesResponseBodyItems) GetMetadataSchema() []*ListKnowledgeBasesResponseBodyItemsMetadataSchema {
	return s.MetadataSchema
}

func (s *ListKnowledgeBasesResponseBodyItems) GetMultimodal() *ListKnowledgeBasesResponseBodyItemsMultimodal {
	return s.Multimodal
}

func (s *ListKnowledgeBasesResponseBodyItems) GetName() *string {
	return s.Name
}

func (s *ListKnowledgeBasesResponseBodyItems) GetRegionId() *string {
	return s.RegionId
}

func (s *ListKnowledgeBasesResponseBodyItems) GetSearchConfiguration() *ListKnowledgeBasesResponseBodyItemsSearchConfiguration {
	return s.SearchConfiguration
}

func (s *ListKnowledgeBasesResponseBodyItems) GetStatus() *string {
	return s.Status
}

func (s *ListKnowledgeBasesResponseBodyItems) GetTenantId() *string {
	return s.TenantId
}

func (s *ListKnowledgeBasesResponseBodyItems) GetUpdatedAt() *string {
	return s.UpdatedAt
}

func (s *ListKnowledgeBasesResponseBodyItems) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *ListKnowledgeBasesResponseBodyItems) SetAssetTagsEnabled(v bool) *ListKnowledgeBasesResponseBodyItems {
	s.AssetTagsEnabled = &v
	return s
}

func (s *ListKnowledgeBasesResponseBodyItems) SetChunkConfiguration(v *ListKnowledgeBasesResponseBodyItemsChunkConfiguration) *ListKnowledgeBasesResponseBodyItems {
	s.ChunkConfiguration = v
	return s
}

func (s *ListKnowledgeBasesResponseBodyItems) SetConfigurationMode(v string) *ListKnowledgeBasesResponseBodyItems {
	s.ConfigurationMode = &v
	return s
}

func (s *ListKnowledgeBasesResponseBodyItems) SetCreatedAt(v string) *ListKnowledgeBasesResponseBodyItems {
	s.CreatedAt = &v
	return s
}

func (s *ListKnowledgeBasesResponseBodyItems) SetDescription(v string) *ListKnowledgeBasesResponseBodyItems {
	s.Description = &v
	return s
}

func (s *ListKnowledgeBasesResponseBodyItems) SetEmbeddingDimension(v int32) *ListKnowledgeBasesResponseBodyItems {
	s.EmbeddingDimension = &v
	return s
}

func (s *ListKnowledgeBasesResponseBodyItems) SetEmbeddingModel(v string) *ListKnowledgeBasesResponseBodyItems {
	s.EmbeddingModel = &v
	return s
}

func (s *ListKnowledgeBasesResponseBodyItems) SetEncryption(v *ListKnowledgeBasesResponseBodyItemsEncryption) *ListKnowledgeBasesResponseBodyItems {
	s.Encryption = v
	return s
}

func (s *ListKnowledgeBasesResponseBodyItems) SetKnowledgeBaseId(v string) *ListKnowledgeBasesResponseBodyItems {
	s.KnowledgeBaseId = &v
	return s
}

func (s *ListKnowledgeBasesResponseBodyItems) SetLastError(v *ListKnowledgeBasesResponseBodyItemsLastError) *ListKnowledgeBasesResponseBodyItems {
	s.LastError = v
	return s
}

func (s *ListKnowledgeBasesResponseBodyItems) SetMetadataSchema(v []*ListKnowledgeBasesResponseBodyItemsMetadataSchema) *ListKnowledgeBasesResponseBodyItems {
	s.MetadataSchema = v
	return s
}

func (s *ListKnowledgeBasesResponseBodyItems) SetMultimodal(v *ListKnowledgeBasesResponseBodyItemsMultimodal) *ListKnowledgeBasesResponseBodyItems {
	s.Multimodal = v
	return s
}

func (s *ListKnowledgeBasesResponseBodyItems) SetName(v string) *ListKnowledgeBasesResponseBodyItems {
	s.Name = &v
	return s
}

func (s *ListKnowledgeBasesResponseBodyItems) SetRegionId(v string) *ListKnowledgeBasesResponseBodyItems {
	s.RegionId = &v
	return s
}

func (s *ListKnowledgeBasesResponseBodyItems) SetSearchConfiguration(v *ListKnowledgeBasesResponseBodyItemsSearchConfiguration) *ListKnowledgeBasesResponseBodyItems {
	s.SearchConfiguration = v
	return s
}

func (s *ListKnowledgeBasesResponseBodyItems) SetStatus(v string) *ListKnowledgeBasesResponseBodyItems {
	s.Status = &v
	return s
}

func (s *ListKnowledgeBasesResponseBodyItems) SetTenantId(v string) *ListKnowledgeBasesResponseBodyItems {
	s.TenantId = &v
	return s
}

func (s *ListKnowledgeBasesResponseBodyItems) SetUpdatedAt(v string) *ListKnowledgeBasesResponseBodyItems {
	s.UpdatedAt = &v
	return s
}

func (s *ListKnowledgeBasesResponseBodyItems) SetWorkspaceId(v string) *ListKnowledgeBasesResponseBodyItems {
	s.WorkspaceId = &v
	return s
}

func (s *ListKnowledgeBasesResponseBodyItems) Validate() error {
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

type ListKnowledgeBasesResponseBodyItemsChunkConfiguration struct {
	// The heading level. This parameter is required when the strategy is BY_HEADING. Valid values: an integer from 1 to 6. Headings at or above this level are used as boundaries. Deeper headings are retained in the body text. Overlong sections fall back to paragraph or sentence chunking. Documents without headings fall back to intelligent chunking. This parameter is ignored for other strategies and validated by the backend based on the strategy.
	//
	// example:
	//
	// 2
	HeadingLevel *int32 `json:"headingLevel,omitempty" xml:"headingLevel,omitempty"`
	// The maximum chunk size. Valid values: an integer from 1 to 6000. The unit is characters, not tokens, following the EB character length standard. If omitted, the server default value is used.
	//
	// example:
	//
	// 512
	MaxChunkSize *int32 `json:"maxChunkSize,omitempty" xml:"maxChunkSize,omitempty"`
	// The overlap size in characters. This parameter takes effect only when the strategy is BY_LENGTH. Default value: 0. Valid values: an integer greater than or equal to 0 and less than the effective maxChunkSize. The chunk size after overlapping must not exceed the maximum chunk length. This parameter is ignored for other strategies and validated by the backend based on the strategy.
	//
	// example:
	//
	// 40
	OverlapSize *int32 `json:"overlapSize,omitempty" xml:"overlapSize,omitempty"`
	// The text preprocessing rules applied before chunking.
	PreprocessRules *ListKnowledgeBasesResponseBodyItemsChunkConfigurationPreprocessRules `json:"preprocessRules,omitempty" xml:"preprocessRules,omitempty" type:"Struct"`
	// Required and non-empty when the strategy is BY_SEPARATOR. It matches the literal string as a whole without using regular expressions. This parameter is ignored for other strategies.
	//
	// example:
	//
	// \n\n
	Separator *string `json:"separator,omitempty" xml:"separator,omitempty"`
	// The saved chunking strategy. Valid values:
	//
	// - AUTO: Automatic chunking.
	//
	// - BY_SEPARATOR: Chunking by separator.
	//
	// - BY_LENGTH: Chunking by length. This value is returned only for backward compatibility with historical configurations.
	//
	// - BY_HEADING: Chunking by heading. This value is returned only for backward compatibility with historical configurations.
	//
	// Only AUTO and BY_SEPARATOR are accepted when you create or update a configuration.
	//
	// This parameter is required.
	//
	// example:
	//
	// AUTO
	Strategy *string `json:"strategy,omitempty" xml:"strategy,omitempty"`
}

func (s ListKnowledgeBasesResponseBodyItemsChunkConfiguration) String() string {
	return dara.Prettify(s)
}

func (s ListKnowledgeBasesResponseBodyItemsChunkConfiguration) GoString() string {
	return s.String()
}

func (s *ListKnowledgeBasesResponseBodyItemsChunkConfiguration) GetHeadingLevel() *int32 {
	return s.HeadingLevel
}

func (s *ListKnowledgeBasesResponseBodyItemsChunkConfiguration) GetMaxChunkSize() *int32 {
	return s.MaxChunkSize
}

func (s *ListKnowledgeBasesResponseBodyItemsChunkConfiguration) GetOverlapSize() *int32 {
	return s.OverlapSize
}

func (s *ListKnowledgeBasesResponseBodyItemsChunkConfiguration) GetPreprocessRules() *ListKnowledgeBasesResponseBodyItemsChunkConfigurationPreprocessRules {
	return s.PreprocessRules
}

func (s *ListKnowledgeBasesResponseBodyItemsChunkConfiguration) GetSeparator() *string {
	return s.Separator
}

func (s *ListKnowledgeBasesResponseBodyItemsChunkConfiguration) GetStrategy() *string {
	return s.Strategy
}

func (s *ListKnowledgeBasesResponseBodyItemsChunkConfiguration) SetHeadingLevel(v int32) *ListKnowledgeBasesResponseBodyItemsChunkConfiguration {
	s.HeadingLevel = &v
	return s
}

func (s *ListKnowledgeBasesResponseBodyItemsChunkConfiguration) SetMaxChunkSize(v int32) *ListKnowledgeBasesResponseBodyItemsChunkConfiguration {
	s.MaxChunkSize = &v
	return s
}

func (s *ListKnowledgeBasesResponseBodyItemsChunkConfiguration) SetOverlapSize(v int32) *ListKnowledgeBasesResponseBodyItemsChunkConfiguration {
	s.OverlapSize = &v
	return s
}

func (s *ListKnowledgeBasesResponseBodyItemsChunkConfiguration) SetPreprocessRules(v *ListKnowledgeBasesResponseBodyItemsChunkConfigurationPreprocessRules) *ListKnowledgeBasesResponseBodyItemsChunkConfiguration {
	s.PreprocessRules = v
	return s
}

func (s *ListKnowledgeBasesResponseBodyItemsChunkConfiguration) SetSeparator(v string) *ListKnowledgeBasesResponseBodyItemsChunkConfiguration {
	s.Separator = &v
	return s
}

func (s *ListKnowledgeBasesResponseBodyItemsChunkConfiguration) SetStrategy(v string) *ListKnowledgeBasesResponseBodyItemsChunkConfiguration {
	s.Strategy = &v
	return s
}

func (s *ListKnowledgeBasesResponseBodyItemsChunkConfiguration) Validate() error {
	if s.PreprocessRules != nil {
		if err := s.PreprocessRules.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListKnowledgeBasesResponseBodyItemsChunkConfigurationPreprocessRules struct {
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

func (s ListKnowledgeBasesResponseBodyItemsChunkConfigurationPreprocessRules) String() string {
	return dara.Prettify(s)
}

func (s ListKnowledgeBasesResponseBodyItemsChunkConfigurationPreprocessRules) GoString() string {
	return s.String()
}

func (s *ListKnowledgeBasesResponseBodyItemsChunkConfigurationPreprocessRules) GetRemoveUrlsAndEmails() *bool {
	return s.RemoveUrlsAndEmails
}

func (s *ListKnowledgeBasesResponseBodyItemsChunkConfigurationPreprocessRules) GetReplaceConsecutiveWhitespace() *bool {
	return s.ReplaceConsecutiveWhitespace
}

func (s *ListKnowledgeBasesResponseBodyItemsChunkConfigurationPreprocessRules) SetRemoveUrlsAndEmails(v bool) *ListKnowledgeBasesResponseBodyItemsChunkConfigurationPreprocessRules {
	s.RemoveUrlsAndEmails = &v
	return s
}

func (s *ListKnowledgeBasesResponseBodyItemsChunkConfigurationPreprocessRules) SetReplaceConsecutiveWhitespace(v bool) *ListKnowledgeBasesResponseBodyItemsChunkConfigurationPreprocessRules {
	s.ReplaceConsecutiveWhitespace = &v
	return s
}

func (s *ListKnowledgeBasesResponseBodyItemsChunkConfigurationPreprocessRules) Validate() error {
	return dara.Validate(s)
}

type ListKnowledgeBasesResponseBodyItemsEncryption struct {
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
	// The masked key ID returned for identification purposes.
	//
	// example:
	//
	// ****b1c2d3
	MaskedKeyId *string `json:"maskedKeyId,omitempty" xml:"maskedKeyId,omitempty"`
	// The encryption mode. Valid values:
	//
	// - NONE: Resource-level KMS encryption is disabled.
	//
	// - PLATFORM_MANAGED: Platform-managed encryption.
	//
	// - CUSTOMER_MANAGED: Customer-managed key encryption.
	//
	// example:
	//
	// CUSTOMER_MANAGED
	Mode *string `json:"mode,omitempty" xml:"mode,omitempty"`
	// Specifies whether protected processing is enabled for the resource. The key is still verified before processing.
	ProtectedProcessingEnabled *bool `json:"protectedProcessingEnabled,omitempty" xml:"protectedProcessingEnabled,omitempty"`
	// Specifies whether you can query published versions of the knowledge base through existing search portals. This is independent of the verification status of physical encryption for index replicas.
	ProtectedSearchEnabled *bool `json:"protectedSearchEnabled,omitempty" xml:"protectedSearchEnabled,omitempty"`
	// The encryption scope. This field is omitted when the mode is NONE. Valid values:
	//
	// - UNVERIFIED: Coverage pending verification.
	//
	// - ORIGINALS_ONLY: Original files only.
	//
	// - ORIGINALS_AND_PROCESSING: Original files and processed artifacts.
	//
	// - OTS_BASE_TABLES_AND_OSS_BUCKET: Default encryption configuration for OTS base tables and OSS buckets.
	//
	// example:
	//
	// ORIGINALS_ONLY
	Scope *string `json:"scope,omitempty" xml:"scope,omitempty"`
}

func (s ListKnowledgeBasesResponseBodyItemsEncryption) String() string {
	return dara.Prettify(s)
}

func (s ListKnowledgeBasesResponseBodyItemsEncryption) GoString() string {
	return s.String()
}

func (s *ListKnowledgeBasesResponseBodyItemsEncryption) GetCoverageVersion() *string {
	return s.CoverageVersion
}

func (s *ListKnowledgeBasesResponseBodyItemsEncryption) GetKeyStatus() *string {
	return s.KeyStatus
}

func (s *ListKnowledgeBasesResponseBodyItemsEncryption) GetMaskedKeyId() *string {
	return s.MaskedKeyId
}

func (s *ListKnowledgeBasesResponseBodyItemsEncryption) GetMode() *string {
	return s.Mode
}

func (s *ListKnowledgeBasesResponseBodyItemsEncryption) GetProtectedProcessingEnabled() *bool {
	return s.ProtectedProcessingEnabled
}

func (s *ListKnowledgeBasesResponseBodyItemsEncryption) GetProtectedSearchEnabled() *bool {
	return s.ProtectedSearchEnabled
}

func (s *ListKnowledgeBasesResponseBodyItemsEncryption) GetScope() *string {
	return s.Scope
}

func (s *ListKnowledgeBasesResponseBodyItemsEncryption) SetCoverageVersion(v string) *ListKnowledgeBasesResponseBodyItemsEncryption {
	s.CoverageVersion = &v
	return s
}

func (s *ListKnowledgeBasesResponseBodyItemsEncryption) SetKeyStatus(v string) *ListKnowledgeBasesResponseBodyItemsEncryption {
	s.KeyStatus = &v
	return s
}

func (s *ListKnowledgeBasesResponseBodyItemsEncryption) SetMaskedKeyId(v string) *ListKnowledgeBasesResponseBodyItemsEncryption {
	s.MaskedKeyId = &v
	return s
}

func (s *ListKnowledgeBasesResponseBodyItemsEncryption) SetMode(v string) *ListKnowledgeBasesResponseBodyItemsEncryption {
	s.Mode = &v
	return s
}

func (s *ListKnowledgeBasesResponseBodyItemsEncryption) SetProtectedProcessingEnabled(v bool) *ListKnowledgeBasesResponseBodyItemsEncryption {
	s.ProtectedProcessingEnabled = &v
	return s
}

func (s *ListKnowledgeBasesResponseBodyItemsEncryption) SetProtectedSearchEnabled(v bool) *ListKnowledgeBasesResponseBodyItemsEncryption {
	s.ProtectedSearchEnabled = &v
	return s
}

func (s *ListKnowledgeBasesResponseBodyItemsEncryption) SetScope(v string) *ListKnowledgeBasesResponseBodyItemsEncryption {
	s.Scope = &v
	return s
}

func (s *ListKnowledgeBasesResponseBodyItemsEncryption) Validate() error {
	return dara.Validate(s)
}

type ListKnowledgeBasesResponseBodyItemsLastError struct {
	// The stable product error code. Internal task identifiers, stack traces, and storage addresses are not returned.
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

func (s ListKnowledgeBasesResponseBodyItemsLastError) String() string {
	return dara.Prettify(s)
}

func (s ListKnowledgeBasesResponseBodyItemsLastError) GoString() string {
	return s.String()
}

func (s *ListKnowledgeBasesResponseBodyItemsLastError) GetCode() *string {
	return s.Code
}

func (s *ListKnowledgeBasesResponseBodyItemsLastError) GetMessage() *string {
	return s.Message
}

func (s *ListKnowledgeBasesResponseBodyItemsLastError) SetCode(v string) *ListKnowledgeBasesResponseBodyItemsLastError {
	s.Code = &v
	return s
}

func (s *ListKnowledgeBasesResponseBodyItemsLastError) SetMessage(v string) *ListKnowledgeBasesResponseBodyItemsLastError {
	s.Message = &v
	return s
}

func (s *ListKnowledgeBasesResponseBodyItemsLastError) Validate() error {
	return dara.Validate(s)
}

type ListKnowledgeBasesResponseBodyItemsMetadataSchema struct {
	// The name of the metadata field for the knowledge base in the workspace. The name must be unique within the same schema and cannot occupy system control fields.
	//
	// This parameter is required.
	//
	// example:
	//
	// department
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The data type of the field. Valid values: STRING, LONG, DOUBLE, BOOLEAN, and DATETIME. Uploaded and updated string values are parsed by the backend based on this type. Nested objects are not accepted.
	//
	// This parameter is required.
	//
	// example:
	//
	// STRING
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
	// The fixed value or system variable name. Supported system variables include DOCUMENT_NAME, FILE_TYPE, FILE_SIZE, DOCUMENT_UPLOAD_TIME, SOURCE_TYPE, SOURCE_URI, and SOURCE_MODIFIED_TIME. In this operation, DOCUMENT_	- refers to the original asset. The variable names are retained for EB compatibility.
	//
	// example:
	//
	// engineering
	Value *string `json:"value,omitempty" xml:"value,omitempty"`
	// The value mode. Valid values: CONSTANT (indicates a constant; if the value is not empty, a fixed value is used, and if no value is configured, the value is assigned during upload) and SYSTEM_VARIABLE (indicates that the value is generated by the system and cannot be overwritten by users). The value mode cannot be modified after the schema is created.
	//
	// This parameter is required.
	//
	// example:
	//
	// CONSTANT
	ValueMode *string `json:"valueMode,omitempty" xml:"valueMode,omitempty"`
}

func (s ListKnowledgeBasesResponseBodyItemsMetadataSchema) String() string {
	return dara.Prettify(s)
}

func (s ListKnowledgeBasesResponseBodyItemsMetadataSchema) GoString() string {
	return s.String()
}

func (s *ListKnowledgeBasesResponseBodyItemsMetadataSchema) GetName() *string {
	return s.Name
}

func (s *ListKnowledgeBasesResponseBodyItemsMetadataSchema) GetType() *string {
	return s.Type
}

func (s *ListKnowledgeBasesResponseBodyItemsMetadataSchema) GetValue() *string {
	return s.Value
}

func (s *ListKnowledgeBasesResponseBodyItemsMetadataSchema) GetValueMode() *string {
	return s.ValueMode
}

func (s *ListKnowledgeBasesResponseBodyItemsMetadataSchema) SetName(v string) *ListKnowledgeBasesResponseBodyItemsMetadataSchema {
	s.Name = &v
	return s
}

func (s *ListKnowledgeBasesResponseBodyItemsMetadataSchema) SetType(v string) *ListKnowledgeBasesResponseBodyItemsMetadataSchema {
	s.Type = &v
	return s
}

func (s *ListKnowledgeBasesResponseBodyItemsMetadataSchema) SetValue(v string) *ListKnowledgeBasesResponseBodyItemsMetadataSchema {
	s.Value = &v
	return s
}

func (s *ListKnowledgeBasesResponseBodyItemsMetadataSchema) SetValueMode(v string) *ListKnowledgeBasesResponseBodyItemsMetadataSchema {
	s.ValueMode = &v
	return s
}

func (s *ListKnowledgeBasesResponseBodyItemsMetadataSchema) Validate() error {
	return dara.Validate(s)
}

type ListKnowledgeBasesResponseBodyItemsMultimodal struct {
	// If multimodal capabilities are disabled, only DOCUMENT is allowed. If multimodal capabilities are enabled and this parameter is omitted or an empty array is passed, all four types (DOCUMENT, IMAGE, AUDIO, and VIDEO) are supported by default. If a non-empty array is passed, only the listed types can be uploaded, and duplicates are not allowed. Pass ["DOCUMENT"] to allow only documents, or ["IMAGE"] to allow only independent images. When multimodal capabilities are enabled and document uploads are allowed, omitting IMAGE does not affect the extraction and retrieval of embedded images in documents. This setting does not restrict query inputs. The response returns the actual allowed upload types.
	//
	// example:
	//
	// ["IMAGE","VIDEO"]
	AssetTypes []*string `json:"assetTypes,omitempty" xml:"assetTypes,omitempty" type:"Repeated"`
	// The audio processing configuration. Settings are available only when AUDIO uploads are allowed. A text embedding model is used after audio transcription. Omit audio to use the default configurations.
	Audio *ListKnowledgeBasesResponseBodyItemsMultimodalAudio `json:"audio,omitempty" xml:"audio,omitempty" type:"Struct"`
	// Specifies whether to enable multimodal capabilities. Default value: false. If set to false, only the document body is parsed, and images in the document are not extracted separately. If set to true, the processing and retrieval of document illustrations and independent media are supported. This parameter cannot be modified after creation.
	//
	// example:
	//
	// false
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
	// Applies to both embedded images in documents and independent images. Omit the image parameter when using the default configurations.
	Image *ListKnowledgeBasesResponseBodyItemsMultimodalImage `json:"image,omitempty" xml:"image,omitempty" type:"Struct"`
	// The text embedding model, dimension, and chunking configuration in custom mode. This parameter can be omitted during creation. This field is not returned in intelligent mode.
	Text *ListKnowledgeBasesResponseBodyItemsMultimodalText `json:"text,omitempty" xml:"text,omitempty" type:"Struct"`
	// The video processing configuration. Settings are available only when VIDEO uploads are allowed. Omit video to use the default configurations.
	Video *ListKnowledgeBasesResponseBodyItemsMultimodalVideo `json:"video,omitempty" xml:"video,omitempty" type:"Struct"`
}

func (s ListKnowledgeBasesResponseBodyItemsMultimodal) String() string {
	return dara.Prettify(s)
}

func (s ListKnowledgeBasesResponseBodyItemsMultimodal) GoString() string {
	return s.String()
}

func (s *ListKnowledgeBasesResponseBodyItemsMultimodal) GetAssetTypes() []*string {
	return s.AssetTypes
}

func (s *ListKnowledgeBasesResponseBodyItemsMultimodal) GetAudio() *ListKnowledgeBasesResponseBodyItemsMultimodalAudio {
	return s.Audio
}

func (s *ListKnowledgeBasesResponseBodyItemsMultimodal) GetEnabled() *bool {
	return s.Enabled
}

func (s *ListKnowledgeBasesResponseBodyItemsMultimodal) GetImage() *ListKnowledgeBasesResponseBodyItemsMultimodalImage {
	return s.Image
}

func (s *ListKnowledgeBasesResponseBodyItemsMultimodal) GetText() *ListKnowledgeBasesResponseBodyItemsMultimodalText {
	return s.Text
}

func (s *ListKnowledgeBasesResponseBodyItemsMultimodal) GetVideo() *ListKnowledgeBasesResponseBodyItemsMultimodalVideo {
	return s.Video
}

func (s *ListKnowledgeBasesResponseBodyItemsMultimodal) SetAssetTypes(v []*string) *ListKnowledgeBasesResponseBodyItemsMultimodal {
	s.AssetTypes = v
	return s
}

func (s *ListKnowledgeBasesResponseBodyItemsMultimodal) SetAudio(v *ListKnowledgeBasesResponseBodyItemsMultimodalAudio) *ListKnowledgeBasesResponseBodyItemsMultimodal {
	s.Audio = v
	return s
}

func (s *ListKnowledgeBasesResponseBodyItemsMultimodal) SetEnabled(v bool) *ListKnowledgeBasesResponseBodyItemsMultimodal {
	s.Enabled = &v
	return s
}

func (s *ListKnowledgeBasesResponseBodyItemsMultimodal) SetImage(v *ListKnowledgeBasesResponseBodyItemsMultimodalImage) *ListKnowledgeBasesResponseBodyItemsMultimodal {
	s.Image = v
	return s
}

func (s *ListKnowledgeBasesResponseBodyItemsMultimodal) SetText(v *ListKnowledgeBasesResponseBodyItemsMultimodalText) *ListKnowledgeBasesResponseBodyItemsMultimodal {
	s.Text = v
	return s
}

func (s *ListKnowledgeBasesResponseBodyItemsMultimodal) SetVideo(v *ListKnowledgeBasesResponseBodyItemsMultimodalVideo) *ListKnowledgeBasesResponseBodyItemsMultimodal {
	s.Video = v
	return s
}

func (s *ListKnowledgeBasesResponseBodyItemsMultimodal) Validate() error {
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

type ListKnowledgeBasesResponseBodyItemsMultimodalAudio struct {
	// The audio chunking strategy. Valid values:
	//
	// - AUTO: Automatically chunks audio based on speech content.
	//
	// - FIXED_DURATION: Chunks audio by a fixed duration.
	//
	// Default value: AUTO.
	//
	// example:
	//
	// FIXED_DURATION
	ChunkStrategy *string `json:"chunkStrategy,omitempty" xml:"chunkStrategy,omitempty"`
	// The audio chunk duration in seconds. Valid values: an integer from 1 to 600. This parameter is required only when chunkStrategy is set to FIXED_DURATION. Do not specify this parameter for automatic chunking.
	//
	// example:
	//
	// 6
	SegmentSeconds *int32 `json:"segmentSeconds,omitempty" xml:"segmentSeconds,omitempty"`
}

func (s ListKnowledgeBasesResponseBodyItemsMultimodalAudio) String() string {
	return dara.Prettify(s)
}

func (s ListKnowledgeBasesResponseBodyItemsMultimodalAudio) GoString() string {
	return s.String()
}

func (s *ListKnowledgeBasesResponseBodyItemsMultimodalAudio) GetChunkStrategy() *string {
	return s.ChunkStrategy
}

func (s *ListKnowledgeBasesResponseBodyItemsMultimodalAudio) GetSegmentSeconds() *int32 {
	return s.SegmentSeconds
}

func (s *ListKnowledgeBasesResponseBodyItemsMultimodalAudio) SetChunkStrategy(v string) *ListKnowledgeBasesResponseBodyItemsMultimodalAudio {
	s.ChunkStrategy = &v
	return s
}

func (s *ListKnowledgeBasesResponseBodyItemsMultimodalAudio) SetSegmentSeconds(v int32) *ListKnowledgeBasesResponseBodyItemsMultimodalAudio {
	s.SegmentSeconds = &v
	return s
}

func (s *ListKnowledgeBasesResponseBodyItemsMultimodalAudio) Validate() error {
	return dara.Validate(s)
}

type ListKnowledgeBasesResponseBodyItemsMultimodalImage struct {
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
	// The vector model shared by embedded images in documents and independent images. If omitted, the model is selected based on the region where the knowledge base is located. Select a model available in the current region.
	//
	// example:
	//
	// qwen3-vl-embedding
	EmbeddingModel *string `json:"embeddingModel,omitempty" xml:"embeddingModel,omitempty"`
}

func (s ListKnowledgeBasesResponseBodyItemsMultimodalImage) String() string {
	return dara.Prettify(s)
}

func (s ListKnowledgeBasesResponseBodyItemsMultimodalImage) GoString() string {
	return s.String()
}

func (s *ListKnowledgeBasesResponseBodyItemsMultimodalImage) GetChunkStrategy() *string {
	return s.ChunkStrategy
}

func (s *ListKnowledgeBasesResponseBodyItemsMultimodalImage) GetEmbeddingDimension() *int32 {
	return s.EmbeddingDimension
}

func (s *ListKnowledgeBasesResponseBodyItemsMultimodalImage) GetEmbeddingModel() *string {
	return s.EmbeddingModel
}

func (s *ListKnowledgeBasesResponseBodyItemsMultimodalImage) SetChunkStrategy(v string) *ListKnowledgeBasesResponseBodyItemsMultimodalImage {
	s.ChunkStrategy = &v
	return s
}

func (s *ListKnowledgeBasesResponseBodyItemsMultimodalImage) SetEmbeddingDimension(v int32) *ListKnowledgeBasesResponseBodyItemsMultimodalImage {
	s.EmbeddingDimension = &v
	return s
}

func (s *ListKnowledgeBasesResponseBodyItemsMultimodalImage) SetEmbeddingModel(v string) *ListKnowledgeBasesResponseBodyItemsMultimodalImage {
	s.EmbeddingModel = &v
	return s
}

func (s *ListKnowledgeBasesResponseBodyItemsMultimodalImage) Validate() error {
	return dara.Validate(s)
}

type ListKnowledgeBasesResponseBodyItemsMultimodalText struct {
	// Automatic chunking is used by default. Modifications apply to newly uploaded or reprocessed documents.
	ChunkConfiguration *ListKnowledgeBasesResponseBodyItemsMultimodalTextChunkConfiguration `json:"chunkConfiguration,omitempty" xml:"chunkConfiguration,omitempty" type:"Struct"`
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

func (s ListKnowledgeBasesResponseBodyItemsMultimodalText) String() string {
	return dara.Prettify(s)
}

func (s ListKnowledgeBasesResponseBodyItemsMultimodalText) GoString() string {
	return s.String()
}

func (s *ListKnowledgeBasesResponseBodyItemsMultimodalText) GetChunkConfiguration() *ListKnowledgeBasesResponseBodyItemsMultimodalTextChunkConfiguration {
	return s.ChunkConfiguration
}

func (s *ListKnowledgeBasesResponseBodyItemsMultimodalText) GetEmbeddingDimension() *int32 {
	return s.EmbeddingDimension
}

func (s *ListKnowledgeBasesResponseBodyItemsMultimodalText) GetEmbeddingModel() *string {
	return s.EmbeddingModel
}

func (s *ListKnowledgeBasesResponseBodyItemsMultimodalText) SetChunkConfiguration(v *ListKnowledgeBasesResponseBodyItemsMultimodalTextChunkConfiguration) *ListKnowledgeBasesResponseBodyItemsMultimodalText {
	s.ChunkConfiguration = v
	return s
}

func (s *ListKnowledgeBasesResponseBodyItemsMultimodalText) SetEmbeddingDimension(v int32) *ListKnowledgeBasesResponseBodyItemsMultimodalText {
	s.EmbeddingDimension = &v
	return s
}

func (s *ListKnowledgeBasesResponseBodyItemsMultimodalText) SetEmbeddingModel(v string) *ListKnowledgeBasesResponseBodyItemsMultimodalText {
	s.EmbeddingModel = &v
	return s
}

func (s *ListKnowledgeBasesResponseBodyItemsMultimodalText) Validate() error {
	if s.ChunkConfiguration != nil {
		if err := s.ChunkConfiguration.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListKnowledgeBasesResponseBodyItemsMultimodalTextChunkConfiguration struct {
	// This parameter takes effect only when the strategy is BY_HEADING. The heading level ranges from 1 to 6. Headings with a level number less than or equal to this value are used as chunk boundaries.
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
	// This parameter takes effect only when the strategy is BY_LENGTH. The number of overlapping characters between adjacent chunks. The value must be greater than or equal to 0 and less than maxChunkSize. Default value: 0.
	//
	// example:
	//
	// 40
	OverlapSize *int32 `json:"overlapSize,omitempty" xml:"overlapSize,omitempty"`
	// The text preprocessing rules applied before chunking.
	PreprocessRules *ListKnowledgeBasesResponseBodyItemsMultimodalTextChunkConfigurationPreprocessRules `json:"preprocessRules,omitempty" xml:"preprocessRules,omitempty" type:"Struct"`
	// Required and non-empty when the strategy is BY_SEPARATOR. It matches the literal string as a whole without using regular expressions. This parameter is ignored for other strategies.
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

func (s ListKnowledgeBasesResponseBodyItemsMultimodalTextChunkConfiguration) String() string {
	return dara.Prettify(s)
}

func (s ListKnowledgeBasesResponseBodyItemsMultimodalTextChunkConfiguration) GoString() string {
	return s.String()
}

func (s *ListKnowledgeBasesResponseBodyItemsMultimodalTextChunkConfiguration) GetHeadingLevel() *int32 {
	return s.HeadingLevel
}

func (s *ListKnowledgeBasesResponseBodyItemsMultimodalTextChunkConfiguration) GetMaxChunkSize() *int32 {
	return s.MaxChunkSize
}

func (s *ListKnowledgeBasesResponseBodyItemsMultimodalTextChunkConfiguration) GetOverlapSize() *int32 {
	return s.OverlapSize
}

func (s *ListKnowledgeBasesResponseBodyItemsMultimodalTextChunkConfiguration) GetPreprocessRules() *ListKnowledgeBasesResponseBodyItemsMultimodalTextChunkConfigurationPreprocessRules {
	return s.PreprocessRules
}

func (s *ListKnowledgeBasesResponseBodyItemsMultimodalTextChunkConfiguration) GetSeparator() *string {
	return s.Separator
}

func (s *ListKnowledgeBasesResponseBodyItemsMultimodalTextChunkConfiguration) GetStrategy() *string {
	return s.Strategy
}

func (s *ListKnowledgeBasesResponseBodyItemsMultimodalTextChunkConfiguration) SetHeadingLevel(v int32) *ListKnowledgeBasesResponseBodyItemsMultimodalTextChunkConfiguration {
	s.HeadingLevel = &v
	return s
}

func (s *ListKnowledgeBasesResponseBodyItemsMultimodalTextChunkConfiguration) SetMaxChunkSize(v int32) *ListKnowledgeBasesResponseBodyItemsMultimodalTextChunkConfiguration {
	s.MaxChunkSize = &v
	return s
}

func (s *ListKnowledgeBasesResponseBodyItemsMultimodalTextChunkConfiguration) SetOverlapSize(v int32) *ListKnowledgeBasesResponseBodyItemsMultimodalTextChunkConfiguration {
	s.OverlapSize = &v
	return s
}

func (s *ListKnowledgeBasesResponseBodyItemsMultimodalTextChunkConfiguration) SetPreprocessRules(v *ListKnowledgeBasesResponseBodyItemsMultimodalTextChunkConfigurationPreprocessRules) *ListKnowledgeBasesResponseBodyItemsMultimodalTextChunkConfiguration {
	s.PreprocessRules = v
	return s
}

func (s *ListKnowledgeBasesResponseBodyItemsMultimodalTextChunkConfiguration) SetSeparator(v string) *ListKnowledgeBasesResponseBodyItemsMultimodalTextChunkConfiguration {
	s.Separator = &v
	return s
}

func (s *ListKnowledgeBasesResponseBodyItemsMultimodalTextChunkConfiguration) SetStrategy(v string) *ListKnowledgeBasesResponseBodyItemsMultimodalTextChunkConfiguration {
	s.Strategy = &v
	return s
}

func (s *ListKnowledgeBasesResponseBodyItemsMultimodalTextChunkConfiguration) Validate() error {
	if s.PreprocessRules != nil {
		if err := s.PreprocessRules.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListKnowledgeBasesResponseBodyItemsMultimodalTextChunkConfigurationPreprocessRules struct {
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

func (s ListKnowledgeBasesResponseBodyItemsMultimodalTextChunkConfigurationPreprocessRules) String() string {
	return dara.Prettify(s)
}

func (s ListKnowledgeBasesResponseBodyItemsMultimodalTextChunkConfigurationPreprocessRules) GoString() string {
	return s.String()
}

func (s *ListKnowledgeBasesResponseBodyItemsMultimodalTextChunkConfigurationPreprocessRules) GetRemoveUrlsAndEmails() *bool {
	return s.RemoveUrlsAndEmails
}

func (s *ListKnowledgeBasesResponseBodyItemsMultimodalTextChunkConfigurationPreprocessRules) GetReplaceConsecutiveWhitespace() *bool {
	return s.ReplaceConsecutiveWhitespace
}

func (s *ListKnowledgeBasesResponseBodyItemsMultimodalTextChunkConfigurationPreprocessRules) SetRemoveUrlsAndEmails(v bool) *ListKnowledgeBasesResponseBodyItemsMultimodalTextChunkConfigurationPreprocessRules {
	s.RemoveUrlsAndEmails = &v
	return s
}

func (s *ListKnowledgeBasesResponseBodyItemsMultimodalTextChunkConfigurationPreprocessRules) SetReplaceConsecutiveWhitespace(v bool) *ListKnowledgeBasesResponseBodyItemsMultimodalTextChunkConfigurationPreprocessRules {
	s.ReplaceConsecutiveWhitespace = &v
	return s
}

func (s *ListKnowledgeBasesResponseBodyItemsMultimodalTextChunkConfigurationPreprocessRules) Validate() error {
	return dara.Validate(s)
}

type ListKnowledgeBasesResponseBodyItemsMultimodalVideo struct {
	// The video chunking strategy. Valid values:
	//
	// - AUTO: Automatically chunks video based on video content. This is the default value.
	//
	// - FIXED_DURATION: Chunks video by a fixed duration. The last chunk retains the remaining duration.
	//
	// Default value: AUTO.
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
	// The embedding model used for video chunk frames. If omitted, the model is selected based on the region of the knowledge base. Select a model available in the current region.
	//
	// example:
	//
	// qwen3-vl-embedding
	EmbeddingModel *string `json:"embeddingModel,omitempty" xml:"embeddingModel,omitempty"`
	// The video chunk duration in seconds. Valid values: an integer from 1 to 600. This parameter is required only when chunkStrategy is set to FIXED_DURATION. Do not specify this parameter for automatic chunking.
	//
	// example:
	//
	// 6
	SegmentSeconds *int32 `json:"segmentSeconds,omitempty" xml:"segmentSeconds,omitempty"`
}

func (s ListKnowledgeBasesResponseBodyItemsMultimodalVideo) String() string {
	return dara.Prettify(s)
}

func (s ListKnowledgeBasesResponseBodyItemsMultimodalVideo) GoString() string {
	return s.String()
}

func (s *ListKnowledgeBasesResponseBodyItemsMultimodalVideo) GetChunkStrategy() *string {
	return s.ChunkStrategy
}

func (s *ListKnowledgeBasesResponseBodyItemsMultimodalVideo) GetEmbeddingDimension() *int32 {
	return s.EmbeddingDimension
}

func (s *ListKnowledgeBasesResponseBodyItemsMultimodalVideo) GetEmbeddingModel() *string {
	return s.EmbeddingModel
}

func (s *ListKnowledgeBasesResponseBodyItemsMultimodalVideo) GetSegmentSeconds() *int32 {
	return s.SegmentSeconds
}

func (s *ListKnowledgeBasesResponseBodyItemsMultimodalVideo) SetChunkStrategy(v string) *ListKnowledgeBasesResponseBodyItemsMultimodalVideo {
	s.ChunkStrategy = &v
	return s
}

func (s *ListKnowledgeBasesResponseBodyItemsMultimodalVideo) SetEmbeddingDimension(v int32) *ListKnowledgeBasesResponseBodyItemsMultimodalVideo {
	s.EmbeddingDimension = &v
	return s
}

func (s *ListKnowledgeBasesResponseBodyItemsMultimodalVideo) SetEmbeddingModel(v string) *ListKnowledgeBasesResponseBodyItemsMultimodalVideo {
	s.EmbeddingModel = &v
	return s
}

func (s *ListKnowledgeBasesResponseBodyItemsMultimodalVideo) SetSegmentSeconds(v int32) *ListKnowledgeBasesResponseBodyItemsMultimodalVideo {
	s.SegmentSeconds = &v
	return s
}

func (s *ListKnowledgeBasesResponseBodyItemsMultimodalVideo) Validate() error {
	return dara.Validate(s)
}

type ListKnowledgeBasesResponseBodyItemsSearchConfiguration struct {
	// The retrieve mode. Valid values:
	//
	// - KEYWORD: Keyword retrieve.
	//
	// - VECTOR: Vector retrieve.
	//
	// - HYBRID: Hybrid retrieve.
	//
	// The request parameter takes precedence over the knowledge base configuration. If neither is configured, HYBRID is used.
	//
	// example:
	//
	// HYBRID
	Mode *string `json:"mode,omitempty" xml:"mode,omitempty"`
	// The fusion algorithm. Valid values:
	//
	// - RRF: Reciprocal rank fusion.
	//
	// - WEIGHTED: Weighted normalization fusion.
	//
	// This parameter takes effect only when the search mode is HYBRID. Default value: RRF.
	//
	// example:
	//
	// RRF
	RankAlgorithm *string `json:"rankAlgorithm,omitempty" xml:"rankAlgorithm,omitempty"`
	// Specifies whether reranking is enabled by default. This parameter applies to all three search modes. The request parameter overrides this configuration if explicitly specified. If neither is configured, the value is false.
	//
	// example:
	//
	// false
	RerankEnabled *bool `json:"rerankEnabled,omitempty" xml:"rerankEnabled,omitempty"`
	// The reranking model. Valid values: qwen3-rerank, qwen3.7-text-rerank, gte-rerank-v2, and qwen3-vl-rerank. The request parameter takes precedence over this configuration. If neither is configured, qwen3-rerank is used.
	//
	// example:
	//
	// qwen3-rerank
	RerankModel *string `json:"rerankModel,omitempty" xml:"rerankModel,omitempty"`
	// The k parameter for RRF. The value must be greater than 0. Default value: 60.
	//
	// example:
	//
	// 60
	RrfK *int32 `json:"rrfK,omitempty" xml:"rrfK,omitempty"`
	// The default number of results to return. Maximum value: 100. The request parameter takes precedence over the knowledge base configuration. If neither is configured, 10 is used. The actual number of results may be less than this value after permission and published version filtering.
	//
	// example:
	//
	// 20
	TopK *int32 `json:"topK,omitempty" xml:"topK,omitempty"`
	// The vector path weight for WEIGHTED fusion. Default value: 0.7. The keyword path weight is 1 minus this value.
	//
	// example:
	//
	// 0.7
	VectorWeight *float64 `json:"vectorWeight,omitempty" xml:"vectorWeight,omitempty"`
}

func (s ListKnowledgeBasesResponseBodyItemsSearchConfiguration) String() string {
	return dara.Prettify(s)
}

func (s ListKnowledgeBasesResponseBodyItemsSearchConfiguration) GoString() string {
	return s.String()
}

func (s *ListKnowledgeBasesResponseBodyItemsSearchConfiguration) GetMode() *string {
	return s.Mode
}

func (s *ListKnowledgeBasesResponseBodyItemsSearchConfiguration) GetRankAlgorithm() *string {
	return s.RankAlgorithm
}

func (s *ListKnowledgeBasesResponseBodyItemsSearchConfiguration) GetRerankEnabled() *bool {
	return s.RerankEnabled
}

func (s *ListKnowledgeBasesResponseBodyItemsSearchConfiguration) GetRerankModel() *string {
	return s.RerankModel
}

func (s *ListKnowledgeBasesResponseBodyItemsSearchConfiguration) GetRrfK() *int32 {
	return s.RrfK
}

func (s *ListKnowledgeBasesResponseBodyItemsSearchConfiguration) GetTopK() *int32 {
	return s.TopK
}

func (s *ListKnowledgeBasesResponseBodyItemsSearchConfiguration) GetVectorWeight() *float64 {
	return s.VectorWeight
}

func (s *ListKnowledgeBasesResponseBodyItemsSearchConfiguration) SetMode(v string) *ListKnowledgeBasesResponseBodyItemsSearchConfiguration {
	s.Mode = &v
	return s
}

func (s *ListKnowledgeBasesResponseBodyItemsSearchConfiguration) SetRankAlgorithm(v string) *ListKnowledgeBasesResponseBodyItemsSearchConfiguration {
	s.RankAlgorithm = &v
	return s
}

func (s *ListKnowledgeBasesResponseBodyItemsSearchConfiguration) SetRerankEnabled(v bool) *ListKnowledgeBasesResponseBodyItemsSearchConfiguration {
	s.RerankEnabled = &v
	return s
}

func (s *ListKnowledgeBasesResponseBodyItemsSearchConfiguration) SetRerankModel(v string) *ListKnowledgeBasesResponseBodyItemsSearchConfiguration {
	s.RerankModel = &v
	return s
}

func (s *ListKnowledgeBasesResponseBodyItemsSearchConfiguration) SetRrfK(v int32) *ListKnowledgeBasesResponseBodyItemsSearchConfiguration {
	s.RrfK = &v
	return s
}

func (s *ListKnowledgeBasesResponseBodyItemsSearchConfiguration) SetTopK(v int32) *ListKnowledgeBasesResponseBodyItemsSearchConfiguration {
	s.TopK = &v
	return s
}

func (s *ListKnowledgeBasesResponseBodyItemsSearchConfiguration) SetVectorWeight(v float64) *ListKnowledgeBasesResponseBodyItemsSearchConfiguration {
	s.VectorWeight = &v
	return s
}

func (s *ListKnowledgeBasesResponseBodyItemsSearchConfiguration) Validate() error {
	return dara.Validate(s)
}

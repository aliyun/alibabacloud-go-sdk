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
	// The description of the masking result.
	//
	// example:
	//
	// success
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// The token used to continue pagination. Pass the nextToken value from the previous response. If the value is empty, pagination ends.
	//
	// example:
	//
	// eyJvZmZzZXQiOjIwfQ==
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	// The request trace ID.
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
	// The valid configuration with default values resolved. It only affects subsequently uploaded or explicitly reprocessed assets.
	ChunkConfiguration *ListKnowledgeBasesResponseBodyItemsChunkConfiguration `json:"chunkConfiguration,omitempty" xml:"chunkConfiguration,omitempty" type:"Struct"`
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
	// The effective vector dimensions. Default value: 1024. It cannot be modified after creation.
	//
	// example:
	//
	// 1024
	EmbeddingDimension *int32 `json:"embeddingDimension,omitempty" xml:"embeddingDimension,omitempty"`
	// The name of the effective model. It cannot be modified after creation. Default value: text-embedding-v4.
	//
	// example:
	//
	// text-embedding-v4
	EmbeddingModel *string `json:"embeddingModel,omitempty" xml:"embeddingModel,omitempty"`
	// The stable knowledge base ID generated by the platform. It is persistently bound to the tenantId and workspaceId. Queries and modifications must verify all three IDs simultaneously. Access based solely on the knowledge base ID is not allowed.
	//
	// example:
	//
	// kb-001
	KnowledgeBaseId *string `json:"knowledgeBaseId,omitempty" xml:"knowledgeBaseId,omitempty"`
	// The redacted error summary for failed lifecycle operations.
	//
	// if can be null:
	// true
	LastError *ListKnowledgeBasesResponseBodyItemsLastError `json:"lastError,omitempty" xml:"lastError,omitempty" type:"Struct"`
	// The metadata schema is determined during creation and cannot be modified afterward. It includes constant or system variable configurations.
	MetadataSchema []*ListKnowledgeBasesResponseBodyItemsMetadataSchema `json:"metadataSchema,omitempty" xml:"metadataSchema,omitempty" type:"Repeated"`
	// The display name of the knowledge base.
	//
	// example:
	//
	// product-docs
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The region where the knowledge base is located. This is consistent with the associated workspace and is maintained by the server.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"regionId,omitempty" xml:"regionId,omitempty"`
	// The valid search configuration with platform default values resolved. It can be overridden by a single search request.
	SearchConfiguration *ListKnowledgeBasesResponseBodyItemsSearchConfiguration `json:"searchConfiguration,omitempty" xml:"searchConfiguration,omitempty" type:"Struct"`
	// You can call the GetKnowledgeBase and ListKnowledgeBases operations to query the creation progress. Creating indicates that the knowledge base is being created. Active indicates that the knowledge base is created. CreateFailed indicates that the creation failed. A deletion acceptance response may return Deleting, DeleteFailed, or Deleted. After a deletion request is accepted, GetKnowledgeBase indicates that the resource does not exist, ListKnowledgeBases no longer displays the resource, and the system continues to clean up the resource in the background. For the cause of a creation failure, see lastError.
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

func (s ListKnowledgeBasesResponseBodyItems) String() string {
	return dara.Prettify(s)
}

func (s ListKnowledgeBasesResponseBodyItems) GoString() string {
	return s.String()
}

func (s *ListKnowledgeBasesResponseBodyItems) GetChunkConfiguration() *ListKnowledgeBasesResponseBodyItemsChunkConfiguration {
	return s.ChunkConfiguration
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

func (s *ListKnowledgeBasesResponseBodyItems) GetKnowledgeBaseId() *string {
	return s.KnowledgeBaseId
}

func (s *ListKnowledgeBasesResponseBodyItems) GetLastError() *ListKnowledgeBasesResponseBodyItemsLastError {
	return s.LastError
}

func (s *ListKnowledgeBasesResponseBodyItems) GetMetadataSchema() []*ListKnowledgeBasesResponseBodyItemsMetadataSchema {
	return s.MetadataSchema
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

func (s *ListKnowledgeBasesResponseBodyItems) SetChunkConfiguration(v *ListKnowledgeBasesResponseBodyItemsChunkConfiguration) *ListKnowledgeBasesResponseBodyItems {
	s.ChunkConfiguration = v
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
	if s.SearchConfiguration != nil {
		if err := s.SearchConfiguration.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListKnowledgeBasesResponseBodyItemsChunkConfiguration struct {
	// This parameter is required when the strategy is BY_HEADING. Valid values: 1 to 6. Headings at or above this level are used as boundaries. Deeper headings are retained in the body text. Overlong sections fall back to paragraph or sentence splitting. Documents without headings fall back to intelligent splitting. It is ignored for other strategies and verified by the backend based on the strategy.
	//
	// example:
	//
	// 2
	HeadingLevel *int32 `json:"headingLevel,omitempty" xml:"headingLevel,omitempty"`
	// Valid values: 1 to 6000 characters. This uses the character length metric of EB, not the number of tokens. If this parameter is omitted, the server-side default value is used.
	//
	// example:
	//
	// 512
	MaxChunkSize *int32 `json:"maxChunkSize,omitempty" xml:"maxChunkSize,omitempty"`
	// This parameter takes effect only when the strategy is BY_LENGTH. The unit is characters. Default value: 0. The valid value must be greater than or equal to 0 and less than the valid maxChunkSize. The length after overlapping must not exceed the maximum chunk length. It is ignored for other strategies and verified by the backend based on the strategy.
	//
	// example:
	//
	// 40
	OverlapSize *int32 `json:"overlapSize,omitempty" xml:"overlapSize,omitempty"`
	// The text preprocessing rules before splitting.
	PreprocessRules *ListKnowledgeBasesResponseBodyItemsChunkConfigurationPreprocessRules `json:"preprocessRules,omitempty" xml:"preprocessRules,omitempty" type:"Struct"`
	// This parameter is required and cannot be empty when the strategy is BY_SEPARATOR. It matches the entire literal string without using regular expressions. It is ignored for other strategies.
	//
	// example:
	//
	// \n\n
	Separator *string `json:"separator,omitempty" xml:"separator,omitempty"`
	// The saved chunking strategy. AUTO indicates automatic chunking. BY_SEPARATOR indicates chunking by separator. BY_LENGTH and BY_HEADING are returned only for compatibility with historical configurations. Only AUTO and BY_SEPARATOR are accepted when you create or update a configuration in the first phase.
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

type ListKnowledgeBasesResponseBodyItemsLastError struct {
	// The stable product error code. Internal task identifiers, stack traces, or storage addresses are not returned.
	//
	// example:
	//
	// ProcessingFailed
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The redacted error summary that can be displayed to users.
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
	// The metadata field name of the knowledge base within the workspace. It must be unique within the same schema and must not use reserved system control fields.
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
	// The fixed value or system variable name. The following variables are supported: DOCUMENT_NAME, FILE_TYPE, FILE_SIZE, DOCUMENT_UPLOAD_TIME, SOURCE_TYPE, SOURCE_URI, and SOURCE_MODIFIED_TIME. DOCUMENT_	- refers to the original asset in this API operation. The variable names are retained for EB compatibility.
	//
	// example:
	//
	// engineering
	Value *string `json:"value,omitempty" xml:"value,omitempty"`
	// CONSTANT indicates a constant: if the value is not empty, a fixed value is used. If no value is configured, it is assigned during upload. SYSTEM_VARIABLE indicates that the value is generated by the system and must not be overwritten by the customer. The schema cannot be modified after creation.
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

type ListKnowledgeBasesResponseBodyItemsSearchConfiguration struct {
	// KEYWORD indicates keyword retrieval. VECTOR indicates vector retrieval. HYBRID indicates hybrid retrieval. The request configuration takes precedence over the knowledge base configuration. If neither is configured, HYBRID is used to retrieve results.
	//
	// example:
	//
	// HYBRID
	Mode *string `json:"mode,omitempty" xml:"mode,omitempty"`
	// RRF indicates reciprocal rank fusion. WEIGHTED indicates weighted normalization fusion. This parameter takes effect only when the mode is HYBRID. Default value: RRF.
	//
	// example:
	//
	// RRF
	RankAlgorithm *string `json:"rankAlgorithm,omitempty" xml:"rankAlgorithm,omitempty"`
	// This parameter applies to all three search modes. If explicitly specified in the request, it overrides this configuration. If neither is configured, the value is false.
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
	// The k parameter for RRF. Default value: 60. The value must be greater than 0.
	//
	// example:
	//
	// 60
	RrfK *int32 `json:"rrfK,omitempty" xml:"rrfK,omitempty"`
	// A maximum of 100 results can be returned. The request configuration takes precedence over the knowledge base configuration. If neither is configured, 10 is used. The actual number of results may be less than this value after permission and release version filtering.
	//
	// example:
	//
	// 20
	TopK *int32 `json:"topK,omitempty" xml:"topK,omitempty"`
	// The vector path weight for WEIGHTED. Default value: 0.7. The keyword path weight is 1 minus this value.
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

// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteKnowledgeBaseResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *DeleteKnowledgeBaseResponseBody
	GetCode() *string
	SetData(v *DeleteKnowledgeBaseResponseBodyData) *DeleteKnowledgeBaseResponseBody
	GetData() *DeleteKnowledgeBaseResponseBodyData
	SetHttpStatusCode(v int32) *DeleteKnowledgeBaseResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *DeleteKnowledgeBaseResponseBody
	GetMessage() *string
	SetRequestId(v string) *DeleteKnowledgeBaseResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *DeleteKnowledgeBaseResponseBody
	GetSuccess() *bool
}

type DeleteKnowledgeBaseResponseBody struct {
	// The stable result code.
	//
	// example:
	//
	// SUCCESS
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// Returns the knowledge base details when a deletion request is accepted. If you repeatedly delete a resource that is in the Deleting or Deleted state, the current state is returned without initiating the cleanup process again. GetKnowledgeBase returns a resource not found error for deleted resources, and ListKnowledgeBases excludes the resource. The backend continues asynchronous cleanup. A successful response does not indicate that physical data cleanup is complete.
	Data *DeleteKnowledgeBaseResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The actual HTTP status code.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"httpStatusCode,omitempty" xml:"httpStatusCode,omitempty"`
	// The data masking result description.
	//
	// example:
	//
	// success
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// The request trace ID.
	//
	// example:
	//
	// 01A00000-0000-0000-0000-000000000001
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// Indicates whether the request is successful.
	Success *bool `json:"success,omitempty" xml:"success,omitempty"`
}

func (s DeleteKnowledgeBaseResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DeleteKnowledgeBaseResponseBody) GoString() string {
	return s.String()
}

func (s *DeleteKnowledgeBaseResponseBody) GetCode() *string {
	return s.Code
}

func (s *DeleteKnowledgeBaseResponseBody) GetData() *DeleteKnowledgeBaseResponseBodyData {
	return s.Data
}

func (s *DeleteKnowledgeBaseResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *DeleteKnowledgeBaseResponseBody) GetMessage() *string {
	return s.Message
}

func (s *DeleteKnowledgeBaseResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DeleteKnowledgeBaseResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DeleteKnowledgeBaseResponseBody) SetCode(v string) *DeleteKnowledgeBaseResponseBody {
	s.Code = &v
	return s
}

func (s *DeleteKnowledgeBaseResponseBody) SetData(v *DeleteKnowledgeBaseResponseBodyData) *DeleteKnowledgeBaseResponseBody {
	s.Data = v
	return s
}

func (s *DeleteKnowledgeBaseResponseBody) SetHttpStatusCode(v int32) *DeleteKnowledgeBaseResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *DeleteKnowledgeBaseResponseBody) SetMessage(v string) *DeleteKnowledgeBaseResponseBody {
	s.Message = &v
	return s
}

func (s *DeleteKnowledgeBaseResponseBody) SetRequestId(v string) *DeleteKnowledgeBaseResponseBody {
	s.RequestId = &v
	return s
}

func (s *DeleteKnowledgeBaseResponseBody) SetSuccess(v bool) *DeleteKnowledgeBaseResponseBody {
	s.Success = &v
	return s
}

func (s *DeleteKnowledgeBaseResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DeleteKnowledgeBaseResponseBodyData struct {
	// The valid configuration with default values resolved. It only affects subsequently uploaded or explicitly reprocessed assets.
	ChunkConfiguration *DeleteKnowledgeBaseResponseBodyDataChunkConfiguration `json:"chunkConfiguration,omitempty" xml:"chunkConfiguration,omitempty" type:"Struct"`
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
	// The actual effective vector dimensions. Default value: 1024. It cannot be modified after creation.
	//
	// example:
	//
	// 1024
	EmbeddingDimension *int32 `json:"embeddingDimension,omitempty" xml:"embeddingDimension,omitempty"`
	// The actual effective model name. It cannot be modified after creation. Default value: text-embedding-v4.
	//
	// example:
	//
	// text-embedding-v4
	EmbeddingModel *string `json:"embeddingModel,omitempty" xml:"embeddingModel,omitempty"`
	// The masking configuration and status of the knowledge base with customer-managed keys.
	Encryption *DeleteKnowledgeBaseResponseBodyDataEncryption `json:"encryption,omitempty" xml:"encryption,omitempty" type:"Struct"`
	// The stable knowledge base ID generated by the platform. It is persistently bound to the tenantId and workspaceId. Queries and modifications must verify all three identifiers simultaneously. Access based solely on the ID is not allowed.
	//
	// example:
	//
	// kb-001
	KnowledgeBaseId *string `json:"knowledgeBaseId,omitempty" xml:"knowledgeBaseId,omitempty"`
	// The masked error summary when a lifecycle operation fails.
	//
	// if can be null:
	// true
	LastError *DeleteKnowledgeBaseResponseBodyDataLastError `json:"lastError,omitempty" xml:"lastError,omitempty" type:"Struct"`
	// The metadata schema. It is determined upon creation and cannot be modified afterward. It includes constant or system variable configurations.
	MetadataSchema []*DeleteKnowledgeBaseResponseBodyDataMetadataSchema `json:"metadataSchema,omitempty" xml:"metadataSchema,omitempty" type:"Repeated"`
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
	// The valid search configuration with platform default values resolved. It can be overridden by a single search request.
	SearchConfiguration *DeleteKnowledgeBaseResponseBodyDataSearchConfiguration `json:"searchConfiguration,omitempty" xml:"searchConfiguration,omitempty" type:"Struct"`
	// You can use GetKnowledgeBase and ListKnowledgeBases to query the creation progress. Creating indicates that the creation is in progress, Active indicates that the creation is successful, and CreateFailed indicates that the creation failed. A deletion acceptance response may return Deleting, DeleteFailed, or Deleted. After a deletion request is accepted, GetKnowledgeBase returns a resource not found error, ListKnowledgeBases no longer displays the resource, and the backend continues the cleanup process. For the cause of a creation failure, see lastError.
	//
	// example:
	//
	// Deleting
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The read-only tenant ownership. It is resolved by Magic based on the trusted gateway call identity and bound during creation. It is consistent with the tenant of the workspace to which the resource belongs. Client-specified or modified values are not accepted.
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

func (s DeleteKnowledgeBaseResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s DeleteKnowledgeBaseResponseBodyData) GoString() string {
	return s.String()
}

func (s *DeleteKnowledgeBaseResponseBodyData) GetChunkConfiguration() *DeleteKnowledgeBaseResponseBodyDataChunkConfiguration {
	return s.ChunkConfiguration
}

func (s *DeleteKnowledgeBaseResponseBodyData) GetCreatedAt() *string {
	return s.CreatedAt
}

func (s *DeleteKnowledgeBaseResponseBodyData) GetDescription() *string {
	return s.Description
}

func (s *DeleteKnowledgeBaseResponseBodyData) GetEmbeddingDimension() *int32 {
	return s.EmbeddingDimension
}

func (s *DeleteKnowledgeBaseResponseBodyData) GetEmbeddingModel() *string {
	return s.EmbeddingModel
}

func (s *DeleteKnowledgeBaseResponseBodyData) GetEncryption() *DeleteKnowledgeBaseResponseBodyDataEncryption {
	return s.Encryption
}

func (s *DeleteKnowledgeBaseResponseBodyData) GetKnowledgeBaseId() *string {
	return s.KnowledgeBaseId
}

func (s *DeleteKnowledgeBaseResponseBodyData) GetLastError() *DeleteKnowledgeBaseResponseBodyDataLastError {
	return s.LastError
}

func (s *DeleteKnowledgeBaseResponseBodyData) GetMetadataSchema() []*DeleteKnowledgeBaseResponseBodyDataMetadataSchema {
	return s.MetadataSchema
}

func (s *DeleteKnowledgeBaseResponseBodyData) GetName() *string {
	return s.Name
}

func (s *DeleteKnowledgeBaseResponseBodyData) GetRegionId() *string {
	return s.RegionId
}

func (s *DeleteKnowledgeBaseResponseBodyData) GetSearchConfiguration() *DeleteKnowledgeBaseResponseBodyDataSearchConfiguration {
	return s.SearchConfiguration
}

func (s *DeleteKnowledgeBaseResponseBodyData) GetStatus() *string {
	return s.Status
}

func (s *DeleteKnowledgeBaseResponseBodyData) GetTenantId() *string {
	return s.TenantId
}

func (s *DeleteKnowledgeBaseResponseBodyData) GetUpdatedAt() *string {
	return s.UpdatedAt
}

func (s *DeleteKnowledgeBaseResponseBodyData) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *DeleteKnowledgeBaseResponseBodyData) SetChunkConfiguration(v *DeleteKnowledgeBaseResponseBodyDataChunkConfiguration) *DeleteKnowledgeBaseResponseBodyData {
	s.ChunkConfiguration = v
	return s
}

func (s *DeleteKnowledgeBaseResponseBodyData) SetCreatedAt(v string) *DeleteKnowledgeBaseResponseBodyData {
	s.CreatedAt = &v
	return s
}

func (s *DeleteKnowledgeBaseResponseBodyData) SetDescription(v string) *DeleteKnowledgeBaseResponseBodyData {
	s.Description = &v
	return s
}

func (s *DeleteKnowledgeBaseResponseBodyData) SetEmbeddingDimension(v int32) *DeleteKnowledgeBaseResponseBodyData {
	s.EmbeddingDimension = &v
	return s
}

func (s *DeleteKnowledgeBaseResponseBodyData) SetEmbeddingModel(v string) *DeleteKnowledgeBaseResponseBodyData {
	s.EmbeddingModel = &v
	return s
}

func (s *DeleteKnowledgeBaseResponseBodyData) SetEncryption(v *DeleteKnowledgeBaseResponseBodyDataEncryption) *DeleteKnowledgeBaseResponseBodyData {
	s.Encryption = v
	return s
}

func (s *DeleteKnowledgeBaseResponseBodyData) SetKnowledgeBaseId(v string) *DeleteKnowledgeBaseResponseBodyData {
	s.KnowledgeBaseId = &v
	return s
}

func (s *DeleteKnowledgeBaseResponseBodyData) SetLastError(v *DeleteKnowledgeBaseResponseBodyDataLastError) *DeleteKnowledgeBaseResponseBodyData {
	s.LastError = v
	return s
}

func (s *DeleteKnowledgeBaseResponseBodyData) SetMetadataSchema(v []*DeleteKnowledgeBaseResponseBodyDataMetadataSchema) *DeleteKnowledgeBaseResponseBodyData {
	s.MetadataSchema = v
	return s
}

func (s *DeleteKnowledgeBaseResponseBodyData) SetName(v string) *DeleteKnowledgeBaseResponseBodyData {
	s.Name = &v
	return s
}

func (s *DeleteKnowledgeBaseResponseBodyData) SetRegionId(v string) *DeleteKnowledgeBaseResponseBodyData {
	s.RegionId = &v
	return s
}

func (s *DeleteKnowledgeBaseResponseBodyData) SetSearchConfiguration(v *DeleteKnowledgeBaseResponseBodyDataSearchConfiguration) *DeleteKnowledgeBaseResponseBodyData {
	s.SearchConfiguration = v
	return s
}

func (s *DeleteKnowledgeBaseResponseBodyData) SetStatus(v string) *DeleteKnowledgeBaseResponseBodyData {
	s.Status = &v
	return s
}

func (s *DeleteKnowledgeBaseResponseBodyData) SetTenantId(v string) *DeleteKnowledgeBaseResponseBodyData {
	s.TenantId = &v
	return s
}

func (s *DeleteKnowledgeBaseResponseBodyData) SetUpdatedAt(v string) *DeleteKnowledgeBaseResponseBodyData {
	s.UpdatedAt = &v
	return s
}

func (s *DeleteKnowledgeBaseResponseBodyData) SetWorkspaceId(v string) *DeleteKnowledgeBaseResponseBodyData {
	s.WorkspaceId = &v
	return s
}

func (s *DeleteKnowledgeBaseResponseBodyData) Validate() error {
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
	if s.SearchConfiguration != nil {
		if err := s.SearchConfiguration.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DeleteKnowledgeBaseResponseBodyDataChunkConfiguration struct {
	// Required when the strategy is BY_HEADING, with a range of 1 to 6. Headings at or below this level are used as boundaries. Deeper headings are retained in the body text. Overlong sections fall back to paragraph or sentence splitting. Documents without headings fall back to intelligent splitting. Ignored for other strategies and validated by the backend based on the strategy.
	//
	// example:
	//
	// 2
	HeadingLevel *int32 `json:"headingLevel,omitempty" xml:"headingLevel,omitempty"`
	// 1 to 6,000 characters. It follows the character length metric of EB and is not the token count. If omitted, the server-side default value is used.
	//
	// example:
	//
	// 512
	MaxChunkSize *int32 `json:"maxChunkSize,omitempty" xml:"maxChunkSize,omitempty"`
	// Takes effect only when the strategy is BY_LENGTH. The unit is characters, and the default value is 0. The valid value must be greater than or equal to 0 and less than the valid maxChunkSize. The length after overlapping must not exceed the maximum chunk length. Ignored for other strategies and validated by the backend based on the strategy.
	//
	// example:
	//
	// 40
	OverlapSize *int32 `json:"overlapSize,omitempty" xml:"overlapSize,omitempty"`
	// The text preprocessing rules before splitting.
	PreprocessRules *DeleteKnowledgeBaseResponseBodyDataChunkConfigurationPreprocessRules `json:"preprocessRules,omitempty" xml:"preprocessRules,omitempty" type:"Struct"`
	// Required and non-empty when the strategy is BY_SEPARATOR. It matches the literal string as a whole without using regular expressions. Ignored for other strategies.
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

func (s DeleteKnowledgeBaseResponseBodyDataChunkConfiguration) String() string {
	return dara.Prettify(s)
}

func (s DeleteKnowledgeBaseResponseBodyDataChunkConfiguration) GoString() string {
	return s.String()
}

func (s *DeleteKnowledgeBaseResponseBodyDataChunkConfiguration) GetHeadingLevel() *int32 {
	return s.HeadingLevel
}

func (s *DeleteKnowledgeBaseResponseBodyDataChunkConfiguration) GetMaxChunkSize() *int32 {
	return s.MaxChunkSize
}

func (s *DeleteKnowledgeBaseResponseBodyDataChunkConfiguration) GetOverlapSize() *int32 {
	return s.OverlapSize
}

func (s *DeleteKnowledgeBaseResponseBodyDataChunkConfiguration) GetPreprocessRules() *DeleteKnowledgeBaseResponseBodyDataChunkConfigurationPreprocessRules {
	return s.PreprocessRules
}

func (s *DeleteKnowledgeBaseResponseBodyDataChunkConfiguration) GetSeparator() *string {
	return s.Separator
}

func (s *DeleteKnowledgeBaseResponseBodyDataChunkConfiguration) GetStrategy() *string {
	return s.Strategy
}

func (s *DeleteKnowledgeBaseResponseBodyDataChunkConfiguration) SetHeadingLevel(v int32) *DeleteKnowledgeBaseResponseBodyDataChunkConfiguration {
	s.HeadingLevel = &v
	return s
}

func (s *DeleteKnowledgeBaseResponseBodyDataChunkConfiguration) SetMaxChunkSize(v int32) *DeleteKnowledgeBaseResponseBodyDataChunkConfiguration {
	s.MaxChunkSize = &v
	return s
}

func (s *DeleteKnowledgeBaseResponseBodyDataChunkConfiguration) SetOverlapSize(v int32) *DeleteKnowledgeBaseResponseBodyDataChunkConfiguration {
	s.OverlapSize = &v
	return s
}

func (s *DeleteKnowledgeBaseResponseBodyDataChunkConfiguration) SetPreprocessRules(v *DeleteKnowledgeBaseResponseBodyDataChunkConfigurationPreprocessRules) *DeleteKnowledgeBaseResponseBodyDataChunkConfiguration {
	s.PreprocessRules = v
	return s
}

func (s *DeleteKnowledgeBaseResponseBodyDataChunkConfiguration) SetSeparator(v string) *DeleteKnowledgeBaseResponseBodyDataChunkConfiguration {
	s.Separator = &v
	return s
}

func (s *DeleteKnowledgeBaseResponseBodyDataChunkConfiguration) SetStrategy(v string) *DeleteKnowledgeBaseResponseBodyDataChunkConfiguration {
	s.Strategy = &v
	return s
}

func (s *DeleteKnowledgeBaseResponseBodyDataChunkConfiguration) Validate() error {
	if s.PreprocessRules != nil {
		if err := s.PreprocessRules.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DeleteKnowledgeBaseResponseBodyDataChunkConfigurationPreprocessRules struct {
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

func (s DeleteKnowledgeBaseResponseBodyDataChunkConfigurationPreprocessRules) String() string {
	return dara.Prettify(s)
}

func (s DeleteKnowledgeBaseResponseBodyDataChunkConfigurationPreprocessRules) GoString() string {
	return s.String()
}

func (s *DeleteKnowledgeBaseResponseBodyDataChunkConfigurationPreprocessRules) GetRemoveUrlsAndEmails() *bool {
	return s.RemoveUrlsAndEmails
}

func (s *DeleteKnowledgeBaseResponseBodyDataChunkConfigurationPreprocessRules) GetReplaceConsecutiveWhitespace() *bool {
	return s.ReplaceConsecutiveWhitespace
}

func (s *DeleteKnowledgeBaseResponseBodyDataChunkConfigurationPreprocessRules) SetRemoveUrlsAndEmails(v bool) *DeleteKnowledgeBaseResponseBodyDataChunkConfigurationPreprocessRules {
	s.RemoveUrlsAndEmails = &v
	return s
}

func (s *DeleteKnowledgeBaseResponseBodyDataChunkConfigurationPreprocessRules) SetReplaceConsecutiveWhitespace(v bool) *DeleteKnowledgeBaseResponseBodyDataChunkConfigurationPreprocessRules {
	s.ReplaceConsecutiveWhitespace = &v
	return s
}

func (s *DeleteKnowledgeBaseResponseBodyDataChunkConfigurationPreprocessRules) Validate() error {
	return dara.Validate(s)
}

type DeleteKnowledgeBaseResponseBodyDataEncryption struct {
	// The version of the verified coverage inventory.
	//
	// example:
	//
	// kb-customer-envelope-index-v1
	CoverageVersion *string `json:"coverageVersion,omitempty" xml:"coverageVersion,omitempty"`
	// The current key probe returns AVAILABLE, ACCESS_DENIED, KEY_DISABLED, KEY_PENDING_DELETION, KEY_NOT_FOUND, or DEPENDENCY_UNAVAILABLE. If real-time probing is not performed, PENDING_VERIFICATION is returned.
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
	// NONE indicates that resource-level KMS encryption is disabled. PLATFORM_MANAGED indicates platform-managed encryption. CUSTOMER_MANAGED indicates customer-managed keys.
	//
	// example:
	//
	// CUSTOMER_MANAGED
	Mode *string `json:"mode,omitempty" xml:"mode,omitempty"`
	// Specifies whether protected processing is enabled for the resource. The key is still verified before processing.
	ProtectedProcessingEnabled *bool `json:"protectedProcessingEnabled,omitempty" xml:"protectedProcessingEnabled,omitempty"`
	// Specifies whether the published version of the knowledge base can be queried through the existing search entry. This is independent of the verification status of the physical encryption of the index replica.
	ProtectedSearchEnabled *bool `json:"protectedSearchEnabled,omitempty" xml:"protectedSearchEnabled,omitempty"`
	// This field is omitted in NONE mode. UNVERIFIED indicates that the coverage is pending verification. ORIGINALS_ONLY indicates original files. ORIGINALS_AND_PROCESSING indicates original files and processed artifacts. OTS_BASE_TABLES_AND_OSS_BUCKET indicates the default encryption configuration for OTS base tables and OSS buckets.
	//
	// example:
	//
	// ORIGINALS_ONLY
	Scope *string `json:"scope,omitempty" xml:"scope,omitempty"`
}

func (s DeleteKnowledgeBaseResponseBodyDataEncryption) String() string {
	return dara.Prettify(s)
}

func (s DeleteKnowledgeBaseResponseBodyDataEncryption) GoString() string {
	return s.String()
}

func (s *DeleteKnowledgeBaseResponseBodyDataEncryption) GetCoverageVersion() *string {
	return s.CoverageVersion
}

func (s *DeleteKnowledgeBaseResponseBodyDataEncryption) GetKeyStatus() *string {
	return s.KeyStatus
}

func (s *DeleteKnowledgeBaseResponseBodyDataEncryption) GetMaskedKeyId() *string {
	return s.MaskedKeyId
}

func (s *DeleteKnowledgeBaseResponseBodyDataEncryption) GetMode() *string {
	return s.Mode
}

func (s *DeleteKnowledgeBaseResponseBodyDataEncryption) GetProtectedProcessingEnabled() *bool {
	return s.ProtectedProcessingEnabled
}

func (s *DeleteKnowledgeBaseResponseBodyDataEncryption) GetProtectedSearchEnabled() *bool {
	return s.ProtectedSearchEnabled
}

func (s *DeleteKnowledgeBaseResponseBodyDataEncryption) GetScope() *string {
	return s.Scope
}

func (s *DeleteKnowledgeBaseResponseBodyDataEncryption) SetCoverageVersion(v string) *DeleteKnowledgeBaseResponseBodyDataEncryption {
	s.CoverageVersion = &v
	return s
}

func (s *DeleteKnowledgeBaseResponseBodyDataEncryption) SetKeyStatus(v string) *DeleteKnowledgeBaseResponseBodyDataEncryption {
	s.KeyStatus = &v
	return s
}

func (s *DeleteKnowledgeBaseResponseBodyDataEncryption) SetMaskedKeyId(v string) *DeleteKnowledgeBaseResponseBodyDataEncryption {
	s.MaskedKeyId = &v
	return s
}

func (s *DeleteKnowledgeBaseResponseBodyDataEncryption) SetMode(v string) *DeleteKnowledgeBaseResponseBodyDataEncryption {
	s.Mode = &v
	return s
}

func (s *DeleteKnowledgeBaseResponseBodyDataEncryption) SetProtectedProcessingEnabled(v bool) *DeleteKnowledgeBaseResponseBodyDataEncryption {
	s.ProtectedProcessingEnabled = &v
	return s
}

func (s *DeleteKnowledgeBaseResponseBodyDataEncryption) SetProtectedSearchEnabled(v bool) *DeleteKnowledgeBaseResponseBodyDataEncryption {
	s.ProtectedSearchEnabled = &v
	return s
}

func (s *DeleteKnowledgeBaseResponseBodyDataEncryption) SetScope(v string) *DeleteKnowledgeBaseResponseBodyDataEncryption {
	s.Scope = &v
	return s
}

func (s *DeleteKnowledgeBaseResponseBodyDataEncryption) Validate() error {
	return dara.Validate(s)
}

type DeleteKnowledgeBaseResponseBodyDataLastError struct {
	// The stable product error code. Internal task identifiers, stacks, or storage addresses are not returned.
	//
	// example:
	//
	// ProcessingFailed
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The masked error summary that can be displayed to the user.
	//
	// example:
	//
	// File parsing failed
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
}

func (s DeleteKnowledgeBaseResponseBodyDataLastError) String() string {
	return dara.Prettify(s)
}

func (s DeleteKnowledgeBaseResponseBodyDataLastError) GoString() string {
	return s.String()
}

func (s *DeleteKnowledgeBaseResponseBodyDataLastError) GetCode() *string {
	return s.Code
}

func (s *DeleteKnowledgeBaseResponseBodyDataLastError) GetMessage() *string {
	return s.Message
}

func (s *DeleteKnowledgeBaseResponseBodyDataLastError) SetCode(v string) *DeleteKnowledgeBaseResponseBodyDataLastError {
	s.Code = &v
	return s
}

func (s *DeleteKnowledgeBaseResponseBodyDataLastError) SetMessage(v string) *DeleteKnowledgeBaseResponseBodyDataLastError {
	s.Message = &v
	return s
}

func (s *DeleteKnowledgeBaseResponseBodyDataLastError) Validate() error {
	return dara.Validate(s)
}

type DeleteKnowledgeBaseResponseBodyDataMetadataSchema struct {
	// The name of the metadata field for the knowledge base in the workspace. It must be unique within the same schema and cannot occupy system control fields.
	//
	// This parameter is required.
	//
	// example:
	//
	// department
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The field type, which can be STRING, LONG, DOUBLE, BOOLEAN, or DATETIME. Uploaded and updated string values are parsed by the backend based on this type. Nested objects are not accepted.
	//
	// This parameter is required.
	//
	// example:
	//
	// STRING
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
	// The fixed value or system variable name. The following variables are retained: DOCUMENT_NAME, FILE_TYPE, FILE_SIZE, DOCUMENT_UPLOAD_TIME, SOURCE_TYPE, SOURCE_URI, and SOURCE_MODIFIED_TIME. DOCUMENT_	- refers to the original asset in this API operation, and the variable names are retained for EB compatibility.
	//
	// example:
	//
	// engineering
	Value *string `json:"value,omitempty" xml:"value,omitempty"`
	// The value mode. CONSTANT indicates a constant: a fixed value is used when the value is not empty, and the value is assigned during upload when no value is configured. SYSTEM_VARIABLE indicates that the value is generated by the system and cannot be overwritten by the customer. The schema cannot be modified after creation.
	//
	// This parameter is required.
	//
	// example:
	//
	// CONSTANT
	ValueMode *string `json:"valueMode,omitempty" xml:"valueMode,omitempty"`
}

func (s DeleteKnowledgeBaseResponseBodyDataMetadataSchema) String() string {
	return dara.Prettify(s)
}

func (s DeleteKnowledgeBaseResponseBodyDataMetadataSchema) GoString() string {
	return s.String()
}

func (s *DeleteKnowledgeBaseResponseBodyDataMetadataSchema) GetName() *string {
	return s.Name
}

func (s *DeleteKnowledgeBaseResponseBodyDataMetadataSchema) GetType() *string {
	return s.Type
}

func (s *DeleteKnowledgeBaseResponseBodyDataMetadataSchema) GetValue() *string {
	return s.Value
}

func (s *DeleteKnowledgeBaseResponseBodyDataMetadataSchema) GetValueMode() *string {
	return s.ValueMode
}

func (s *DeleteKnowledgeBaseResponseBodyDataMetadataSchema) SetName(v string) *DeleteKnowledgeBaseResponseBodyDataMetadataSchema {
	s.Name = &v
	return s
}

func (s *DeleteKnowledgeBaseResponseBodyDataMetadataSchema) SetType(v string) *DeleteKnowledgeBaseResponseBodyDataMetadataSchema {
	s.Type = &v
	return s
}

func (s *DeleteKnowledgeBaseResponseBodyDataMetadataSchema) SetValue(v string) *DeleteKnowledgeBaseResponseBodyDataMetadataSchema {
	s.Value = &v
	return s
}

func (s *DeleteKnowledgeBaseResponseBodyDataMetadataSchema) SetValueMode(v string) *DeleteKnowledgeBaseResponseBodyDataMetadataSchema {
	s.ValueMode = &v
	return s
}

func (s *DeleteKnowledgeBaseResponseBodyDataMetadataSchema) Validate() error {
	return dara.Validate(s)
}

type DeleteKnowledgeBaseResponseBodyDataSearchConfiguration struct {
	// KEYWORD indicates keyword retrieval, VECTOR indicates vector retrieval, and HYBRID indicates hybrid retrieval. The request configuration takes precedence over the knowledge base configuration. If neither is configured, HYBRID is used.
	//
	// example:
	//
	// HYBRID
	Mode *string `json:"mode,omitempty" xml:"mode,omitempty"`
	// RRF indicates reciprocal rank fusion, and WEIGHTED indicates weighted normalization fusion. Takes effect only for HYBRID. The system default is RRF.
	//
	// example:
	//
	// RRF
	RankAlgorithm *string `json:"rankAlgorithm,omitempty" xml:"rankAlgorithm,omitempty"`
	// Applies to all three search modes. This configuration is overridden when explicitly specified in the request. If neither is configured, the value is false.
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
	// The k parameter for RRF. The system default is 60, and it must be greater than 0.
	//
	// example:
	//
	// 60
	RrfK *int32 `json:"rrfK,omitempty" xml:"rrfK,omitempty"`
	// Returns a maximum of 100 results. The request configuration takes precedence over the knowledge base configuration. If neither is configured, 10 is used. The actual number of results may be less than this value after permission and published version filtering.
	//
	// example:
	//
	// 20
	TopK *int32 `json:"topK,omitempty" xml:"topK,omitempty"`
	// The vector path weight for WEIGHTED. The system default is 0.7. The keyword path weight is 1 minus this value.
	//
	// example:
	//
	// 0.7
	VectorWeight *float64 `json:"vectorWeight,omitempty" xml:"vectorWeight,omitempty"`
}

func (s DeleteKnowledgeBaseResponseBodyDataSearchConfiguration) String() string {
	return dara.Prettify(s)
}

func (s DeleteKnowledgeBaseResponseBodyDataSearchConfiguration) GoString() string {
	return s.String()
}

func (s *DeleteKnowledgeBaseResponseBodyDataSearchConfiguration) GetMode() *string {
	return s.Mode
}

func (s *DeleteKnowledgeBaseResponseBodyDataSearchConfiguration) GetRankAlgorithm() *string {
	return s.RankAlgorithm
}

func (s *DeleteKnowledgeBaseResponseBodyDataSearchConfiguration) GetRerankEnabled() *bool {
	return s.RerankEnabled
}

func (s *DeleteKnowledgeBaseResponseBodyDataSearchConfiguration) GetRerankModel() *string {
	return s.RerankModel
}

func (s *DeleteKnowledgeBaseResponseBodyDataSearchConfiguration) GetRrfK() *int32 {
	return s.RrfK
}

func (s *DeleteKnowledgeBaseResponseBodyDataSearchConfiguration) GetTopK() *int32 {
	return s.TopK
}

func (s *DeleteKnowledgeBaseResponseBodyDataSearchConfiguration) GetVectorWeight() *float64 {
	return s.VectorWeight
}

func (s *DeleteKnowledgeBaseResponseBodyDataSearchConfiguration) SetMode(v string) *DeleteKnowledgeBaseResponseBodyDataSearchConfiguration {
	s.Mode = &v
	return s
}

func (s *DeleteKnowledgeBaseResponseBodyDataSearchConfiguration) SetRankAlgorithm(v string) *DeleteKnowledgeBaseResponseBodyDataSearchConfiguration {
	s.RankAlgorithm = &v
	return s
}

func (s *DeleteKnowledgeBaseResponseBodyDataSearchConfiguration) SetRerankEnabled(v bool) *DeleteKnowledgeBaseResponseBodyDataSearchConfiguration {
	s.RerankEnabled = &v
	return s
}

func (s *DeleteKnowledgeBaseResponseBodyDataSearchConfiguration) SetRerankModel(v string) *DeleteKnowledgeBaseResponseBodyDataSearchConfiguration {
	s.RerankModel = &v
	return s
}

func (s *DeleteKnowledgeBaseResponseBodyDataSearchConfiguration) SetRrfK(v int32) *DeleteKnowledgeBaseResponseBodyDataSearchConfiguration {
	s.RrfK = &v
	return s
}

func (s *DeleteKnowledgeBaseResponseBodyDataSearchConfiguration) SetTopK(v int32) *DeleteKnowledgeBaseResponseBodyDataSearchConfiguration {
	s.TopK = &v
	return s
}

func (s *DeleteKnowledgeBaseResponseBodyDataSearchConfiguration) SetVectorWeight(v float64) *DeleteKnowledgeBaseResponseBodyDataSearchConfiguration {
	s.VectorWeight = &v
	return s
}

func (s *DeleteKnowledgeBaseResponseBodyDataSearchConfiguration) Validate() error {
	return dara.Validate(s)
}

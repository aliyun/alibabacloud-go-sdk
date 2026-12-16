// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListProtectedKnowledgeBaseAssetsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *ListProtectedKnowledgeBaseAssetsResponseBody
	GetCode() *string
	SetHttpStatusCode(v int32) *ListProtectedKnowledgeBaseAssetsResponseBody
	GetHttpStatusCode() *int32
	SetItems(v []*ListProtectedKnowledgeBaseAssetsResponseBodyItems) *ListProtectedKnowledgeBaseAssetsResponseBody
	GetItems() []*ListProtectedKnowledgeBaseAssetsResponseBodyItems
	SetMaxResults(v int32) *ListProtectedKnowledgeBaseAssetsResponseBody
	GetMaxResults() *int32
	SetMessage(v string) *ListProtectedKnowledgeBaseAssetsResponseBody
	GetMessage() *string
	SetNextToken(v string) *ListProtectedKnowledgeBaseAssetsResponseBody
	GetNextToken() *string
	SetRequestId(v string) *ListProtectedKnowledgeBaseAssetsResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *ListProtectedKnowledgeBaseAssetsResponseBody
	GetSuccess() *bool
}

type ListProtectedKnowledgeBaseAssetsResponseBody struct {
	// The business status code. SUCCESS is returned if the request succeeds, and the corresponding error code is returned if the request fails.
	//
	// example:
	//
	// SUCCESS
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The HTTP status code returned for the request.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"httpStatusCode,omitempty" xml:"httpStatusCode,omitempty"`
	// The protected assets that are verified and visible on the current page.
	Items []*ListProtectedKnowledgeBaseAssetsResponseBodyItems `json:"items,omitempty" xml:"items,omitempty" type:"Repeated"`
	// The page size used for the request.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The processing result of the request. If the request fails, check the cause based on the code parameter.
	//
	// example:
	//
	// success
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// The token used to continue pagination. Pass this token as is to retrieve the next page. If it is empty, pagination ends. Do not use totalCount to determine the next page. Cross-page snapshots are not guaranteed during concurrent uploads, overwrites, deletions, or status changes.
	//
	// example:
	//
	// asset-020
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	// The unique identifier of the request. Provide this ID when troubleshooting issues.
	//
	// example:
	//
	// A4B61D85-7B55-4CE2-A1AC-117D60F34026
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// Indicates whether the request is successful.
	//
	// example:
	//
	// true
	Success *bool `json:"success,omitempty" xml:"success,omitempty"`
}

func (s ListProtectedKnowledgeBaseAssetsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListProtectedKnowledgeBaseAssetsResponseBody) GoString() string {
	return s.String()
}

func (s *ListProtectedKnowledgeBaseAssetsResponseBody) GetCode() *string {
	return s.Code
}

func (s *ListProtectedKnowledgeBaseAssetsResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *ListProtectedKnowledgeBaseAssetsResponseBody) GetItems() []*ListProtectedKnowledgeBaseAssetsResponseBodyItems {
	return s.Items
}

func (s *ListProtectedKnowledgeBaseAssetsResponseBody) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListProtectedKnowledgeBaseAssetsResponseBody) GetMessage() *string {
	return s.Message
}

func (s *ListProtectedKnowledgeBaseAssetsResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *ListProtectedKnowledgeBaseAssetsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListProtectedKnowledgeBaseAssetsResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *ListProtectedKnowledgeBaseAssetsResponseBody) SetCode(v string) *ListProtectedKnowledgeBaseAssetsResponseBody {
	s.Code = &v
	return s
}

func (s *ListProtectedKnowledgeBaseAssetsResponseBody) SetHttpStatusCode(v int32) *ListProtectedKnowledgeBaseAssetsResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *ListProtectedKnowledgeBaseAssetsResponseBody) SetItems(v []*ListProtectedKnowledgeBaseAssetsResponseBodyItems) *ListProtectedKnowledgeBaseAssetsResponseBody {
	s.Items = v
	return s
}

func (s *ListProtectedKnowledgeBaseAssetsResponseBody) SetMaxResults(v int32) *ListProtectedKnowledgeBaseAssetsResponseBody {
	s.MaxResults = &v
	return s
}

func (s *ListProtectedKnowledgeBaseAssetsResponseBody) SetMessage(v string) *ListProtectedKnowledgeBaseAssetsResponseBody {
	s.Message = &v
	return s
}

func (s *ListProtectedKnowledgeBaseAssetsResponseBody) SetNextToken(v string) *ListProtectedKnowledgeBaseAssetsResponseBody {
	s.NextToken = &v
	return s
}

func (s *ListProtectedKnowledgeBaseAssetsResponseBody) SetRequestId(v string) *ListProtectedKnowledgeBaseAssetsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListProtectedKnowledgeBaseAssetsResponseBody) SetSuccess(v bool) *ListProtectedKnowledgeBaseAssetsResponseBody {
	s.Success = &v
	return s
}

func (s *ListProtectedKnowledgeBaseAssetsResponseBody) Validate() error {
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

type ListProtectedKnowledgeBaseAssetsResponseBodyItems struct {
	// The stable ID of the asset. You can specify it when creating an asset. If assetId is not specified but clientToken is provided, the platform stably derives it based on the resource scope and clientToken. If neither is provided, a new asset is created for each request. If overwrite is set to true, a new upload session can be registered for the same asset, and the old published version continues to be used before the new result is published.
	//
	// example:
	//
	// asset-001
	AssetId *string `json:"assetId,omitempty" xml:"assetId,omitempty"`
	// The effective chunk configuration used for the current asset processing. The explicit configuration uploaded takes precedence over the knowledge base default value. Subsequent modifications to the knowledge base configuration do not change this snapshot.
	ChunkConfiguration *ListProtectedKnowledgeBaseAssetsResponseBodyItemsChunkConfiguration `json:"chunkConfiguration,omitempty" xml:"chunkConfiguration,omitempty" type:"Struct"`
	// The total number of chunks in the currently published result. The value is 0 before the first publication. During re-chunking or editing, the published result is still counted.
	//
	// example:
	//
	// 20
	ChunkCount *int32 `json:"chunkCount,omitempty" xml:"chunkCount,omitempty"`
	// The MIME type of the uploaded original file for the asset.
	//
	// example:
	//
	// application/pdf
	ContentType *string `json:"contentType,omitempty" xml:"contentType,omitempty"`
	// The creation time in ISO 8601 UTC format.
	//
	// example:
	//
	// 2026-10-27T02:00:00Z
	CreatedAt *string `json:"createdAt,omitempty" xml:"createdAt,omitempty"`
	// Indicates whether the asset is enabled. If disabled, it is excluded from normal viewing, retrieval, and downloading. Management APIs remain subject to management permissions.
	//
	// example:
	//
	// true
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
	// The file name of the currently uploaded original file. Modifying the display name does not change this value.
	//
	// example:
	//
	// guide.pdf
	FileName *string `json:"fileName,omitempty" xml:"fileName,omitempty"`
	// The knowledge base to which the asset belongs.
	//
	// example:
	//
	// kb-001
	KnowledgeBaseId *string `json:"knowledgeBaseId,omitempty" xml:"knowledgeBaseId,omitempty"`
	// The desensitized error of the current upload or processing. It does not contain internal credentials, paths, or run identifiers.
	LastError *ListProtectedKnowledgeBaseAssetsResponseBodyItemsLastError `json:"lastError,omitempty" xml:"lastError,omitempty" type:"Struct"`
	// The complete list of effective metadata key-value pairs, including constants and system variable results. Patches involving retrieval projections do not overwrite old effective values before new results are published.
	//
	// example:
	//
	// [{"key":"department","value":"engineering"}]
	Metadata []*ListProtectedKnowledgeBaseAssetsResponseBodyItemsMetadata `json:"metadata,omitempty" xml:"metadata,omitempty" type:"Repeated"`
	// The display name of the asset. The default value is the uploaded file name. You can call UpdateAsset to modify the display name.
	//
	// example:
	//
	// guide.pdf
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// Indicates whether the published result is available. The value is true if a published version exists and the asset is not disabled or deleted. It may still be true if re-chunking or editing fails, and is false if the first processing fails.
	//
	// example:
	//
	// true
	PublishedResultAvailable *bool `json:"publishedResultAvailable,omitempty" xml:"publishedResultAvailable,omitempty"`
	// The size of the current original file in bytes. This parameter is not returned before the upload is confirmed. After confirmation, the actual size verified by the OSS HEAD request is returned.
	//
	// example:
	//
	// 102400
	SizeBytes *int64 `json:"sizeBytes,omitempty" xml:"sizeBytes,omitempty"`
	// The last modification time of the source file in UTC epoch milliseconds. This parameter is not returned if it is not provided.
	//
	// example:
	//
	// 1793066400000
	SourceModifiedTime *int64 `json:"sourceModifiedTime,omitempty" xml:"sourceModifiedTime,omitempty"`
	// The import channel of the asset, such as UPLOAD or OSS. It is recorded by the platform based on the trusted access path and is not used to grant access permissions.
	//
	// example:
	//
	// UPLOAD
	SourceType *string `json:"sourceType,omitempty" xml:"sourceType,omitempty"`
	// The URI of the original file source. It is used only for tracing, not for download authorization, and does not trigger server-side fetching.
	//
	// example:
	//
	// oss://source-bucket/path/guide.pdf
	SourceUri *string `json:"sourceUri,omitempty" xml:"sourceUri,omitempty"`
	// The current upload or processing status of the document. Uploads, rebuilds, and chunk body edits are polled through GetAsset. PENDING indicates waiting for processing, PROCESSING indicates processing, COMPLETED indicates that the publication is complete, and FAILED indicates that the final processing failed and lastError is returned. It does not represent the result of a historical request. There is no readable result if the first processing fails. During overwrite uploads, rebuilds, or edits, and after failures, the published result remains readable if the enabled and deleted statuses allow it.
	//
	// example:
	//
	// PROCESSING
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The creation time in ISO 8601 UTC format.
	//
	// example:
	//
	// 2026-10-27T02:05:00Z
	UpdatedAt *string `json:"updatedAt,omitempty" xml:"updatedAt,omitempty"`
	// The workspace to which the asset belongs.
	//
	// example:
	//
	// ws-001
	WorkspaceId *string `json:"workspaceId,omitempty" xml:"workspaceId,omitempty"`
}

func (s ListProtectedKnowledgeBaseAssetsResponseBodyItems) String() string {
	return dara.Prettify(s)
}

func (s ListProtectedKnowledgeBaseAssetsResponseBodyItems) GoString() string {
	return s.String()
}

func (s *ListProtectedKnowledgeBaseAssetsResponseBodyItems) GetAssetId() *string {
	return s.AssetId
}

func (s *ListProtectedKnowledgeBaseAssetsResponseBodyItems) GetChunkConfiguration() *ListProtectedKnowledgeBaseAssetsResponseBodyItemsChunkConfiguration {
	return s.ChunkConfiguration
}

func (s *ListProtectedKnowledgeBaseAssetsResponseBodyItems) GetChunkCount() *int32 {
	return s.ChunkCount
}

func (s *ListProtectedKnowledgeBaseAssetsResponseBodyItems) GetContentType() *string {
	return s.ContentType
}

func (s *ListProtectedKnowledgeBaseAssetsResponseBodyItems) GetCreatedAt() *string {
	return s.CreatedAt
}

func (s *ListProtectedKnowledgeBaseAssetsResponseBodyItems) GetEnabled() *bool {
	return s.Enabled
}

func (s *ListProtectedKnowledgeBaseAssetsResponseBodyItems) GetFileName() *string {
	return s.FileName
}

func (s *ListProtectedKnowledgeBaseAssetsResponseBodyItems) GetKnowledgeBaseId() *string {
	return s.KnowledgeBaseId
}

func (s *ListProtectedKnowledgeBaseAssetsResponseBodyItems) GetLastError() *ListProtectedKnowledgeBaseAssetsResponseBodyItemsLastError {
	return s.LastError
}

func (s *ListProtectedKnowledgeBaseAssetsResponseBodyItems) GetMetadata() []*ListProtectedKnowledgeBaseAssetsResponseBodyItemsMetadata {
	return s.Metadata
}

func (s *ListProtectedKnowledgeBaseAssetsResponseBodyItems) GetName() *string {
	return s.Name
}

func (s *ListProtectedKnowledgeBaseAssetsResponseBodyItems) GetPublishedResultAvailable() *bool {
	return s.PublishedResultAvailable
}

func (s *ListProtectedKnowledgeBaseAssetsResponseBodyItems) GetSizeBytes() *int64 {
	return s.SizeBytes
}

func (s *ListProtectedKnowledgeBaseAssetsResponseBodyItems) GetSourceModifiedTime() *int64 {
	return s.SourceModifiedTime
}

func (s *ListProtectedKnowledgeBaseAssetsResponseBodyItems) GetSourceType() *string {
	return s.SourceType
}

func (s *ListProtectedKnowledgeBaseAssetsResponseBodyItems) GetSourceUri() *string {
	return s.SourceUri
}

func (s *ListProtectedKnowledgeBaseAssetsResponseBodyItems) GetStatus() *string {
	return s.Status
}

func (s *ListProtectedKnowledgeBaseAssetsResponseBodyItems) GetUpdatedAt() *string {
	return s.UpdatedAt
}

func (s *ListProtectedKnowledgeBaseAssetsResponseBodyItems) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *ListProtectedKnowledgeBaseAssetsResponseBodyItems) SetAssetId(v string) *ListProtectedKnowledgeBaseAssetsResponseBodyItems {
	s.AssetId = &v
	return s
}

func (s *ListProtectedKnowledgeBaseAssetsResponseBodyItems) SetChunkConfiguration(v *ListProtectedKnowledgeBaseAssetsResponseBodyItemsChunkConfiguration) *ListProtectedKnowledgeBaseAssetsResponseBodyItems {
	s.ChunkConfiguration = v
	return s
}

func (s *ListProtectedKnowledgeBaseAssetsResponseBodyItems) SetChunkCount(v int32) *ListProtectedKnowledgeBaseAssetsResponseBodyItems {
	s.ChunkCount = &v
	return s
}

func (s *ListProtectedKnowledgeBaseAssetsResponseBodyItems) SetContentType(v string) *ListProtectedKnowledgeBaseAssetsResponseBodyItems {
	s.ContentType = &v
	return s
}

func (s *ListProtectedKnowledgeBaseAssetsResponseBodyItems) SetCreatedAt(v string) *ListProtectedKnowledgeBaseAssetsResponseBodyItems {
	s.CreatedAt = &v
	return s
}

func (s *ListProtectedKnowledgeBaseAssetsResponseBodyItems) SetEnabled(v bool) *ListProtectedKnowledgeBaseAssetsResponseBodyItems {
	s.Enabled = &v
	return s
}

func (s *ListProtectedKnowledgeBaseAssetsResponseBodyItems) SetFileName(v string) *ListProtectedKnowledgeBaseAssetsResponseBodyItems {
	s.FileName = &v
	return s
}

func (s *ListProtectedKnowledgeBaseAssetsResponseBodyItems) SetKnowledgeBaseId(v string) *ListProtectedKnowledgeBaseAssetsResponseBodyItems {
	s.KnowledgeBaseId = &v
	return s
}

func (s *ListProtectedKnowledgeBaseAssetsResponseBodyItems) SetLastError(v *ListProtectedKnowledgeBaseAssetsResponseBodyItemsLastError) *ListProtectedKnowledgeBaseAssetsResponseBodyItems {
	s.LastError = v
	return s
}

func (s *ListProtectedKnowledgeBaseAssetsResponseBodyItems) SetMetadata(v []*ListProtectedKnowledgeBaseAssetsResponseBodyItemsMetadata) *ListProtectedKnowledgeBaseAssetsResponseBodyItems {
	s.Metadata = v
	return s
}

func (s *ListProtectedKnowledgeBaseAssetsResponseBodyItems) SetName(v string) *ListProtectedKnowledgeBaseAssetsResponseBodyItems {
	s.Name = &v
	return s
}

func (s *ListProtectedKnowledgeBaseAssetsResponseBodyItems) SetPublishedResultAvailable(v bool) *ListProtectedKnowledgeBaseAssetsResponseBodyItems {
	s.PublishedResultAvailable = &v
	return s
}

func (s *ListProtectedKnowledgeBaseAssetsResponseBodyItems) SetSizeBytes(v int64) *ListProtectedKnowledgeBaseAssetsResponseBodyItems {
	s.SizeBytes = &v
	return s
}

func (s *ListProtectedKnowledgeBaseAssetsResponseBodyItems) SetSourceModifiedTime(v int64) *ListProtectedKnowledgeBaseAssetsResponseBodyItems {
	s.SourceModifiedTime = &v
	return s
}

func (s *ListProtectedKnowledgeBaseAssetsResponseBodyItems) SetSourceType(v string) *ListProtectedKnowledgeBaseAssetsResponseBodyItems {
	s.SourceType = &v
	return s
}

func (s *ListProtectedKnowledgeBaseAssetsResponseBodyItems) SetSourceUri(v string) *ListProtectedKnowledgeBaseAssetsResponseBodyItems {
	s.SourceUri = &v
	return s
}

func (s *ListProtectedKnowledgeBaseAssetsResponseBodyItems) SetStatus(v string) *ListProtectedKnowledgeBaseAssetsResponseBodyItems {
	s.Status = &v
	return s
}

func (s *ListProtectedKnowledgeBaseAssetsResponseBodyItems) SetUpdatedAt(v string) *ListProtectedKnowledgeBaseAssetsResponseBodyItems {
	s.UpdatedAt = &v
	return s
}

func (s *ListProtectedKnowledgeBaseAssetsResponseBodyItems) SetWorkspaceId(v string) *ListProtectedKnowledgeBaseAssetsResponseBodyItems {
	s.WorkspaceId = &v
	return s
}

func (s *ListProtectedKnowledgeBaseAssetsResponseBodyItems) Validate() error {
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
	if s.Metadata != nil {
		for _, item := range s.Metadata {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListProtectedKnowledgeBaseAssetsResponseBodyItemsChunkConfiguration struct {
	// The heading split level. This parameter is required when the strategy is BY_HEADING, and the value ranges from 1 to 6. Headings at or below this level are used as boundaries. Deeper headings are kept in the body text. Overlong sections fall back to paragraphs or sentences. Documents without headings fall back to intelligent splitting. It is ignored for other strategies and verified by the backend based on the strategy.
	//
	// example:
	//
	// 2
	HeadingLevel *int32 `json:"headingLevel,omitempty" xml:"headingLevel,omitempty"`
	// The maximum chunk length. The value ranges from 1 to 6000 characters. It follows the character length standard of EB and is not the number of tokens. If omitted, the server default value is used.
	//
	// example:
	//
	// 512
	MaxChunkSize *int32 `json:"maxChunkSize,omitempty" xml:"maxChunkSize,omitempty"`
	// The overlap length. This parameter takes effect only when the strategy is BY_LENGTH. The unit is characters, and the default value is 0. The valid value must be greater than or equal to 0 and less than the valid maxChunkSize. The length after overlapping still does not exceed the maximum chunk length. It is ignored for other strategies and verified by the backend based on the strategy.
	//
	// example:
	//
	// 40
	OverlapSize *int32 `json:"overlapSize,omitempty" xml:"overlapSize,omitempty"`
	// The text preprocessing rules before splitting.
	PreprocessRules *ListProtectedKnowledgeBaseAssetsResponseBodyItemsChunkConfigurationPreprocessRules `json:"preprocessRules,omitempty" xml:"preprocessRules,omitempty" type:"Struct"`
	// The separator. This parameter is required and cannot be empty when the strategy is BY_SEPARATOR. It matches the literal string as a whole and does not use regular expressions. It is ignored for other strategies.
	//
	// example:
	//
	// \n\n
	Separator *string `json:"separator,omitempty" xml:"separator,omitempty"`
	// The saved chunking strategy. AUTO indicates automatic chunking, and BY_SEPARATOR indicates chunking by separator. BY_LENGTH and BY_HEADING are returned only for compatibility with historical configurations. Only AUTO and BY_SEPARATOR are accepted when creating or updating configurations in the first phase.
	//
	// This parameter is required.
	//
	// example:
	//
	// AUTO
	Strategy *string `json:"strategy,omitempty" xml:"strategy,omitempty"`
}

func (s ListProtectedKnowledgeBaseAssetsResponseBodyItemsChunkConfiguration) String() string {
	return dara.Prettify(s)
}

func (s ListProtectedKnowledgeBaseAssetsResponseBodyItemsChunkConfiguration) GoString() string {
	return s.String()
}

func (s *ListProtectedKnowledgeBaseAssetsResponseBodyItemsChunkConfiguration) GetHeadingLevel() *int32 {
	return s.HeadingLevel
}

func (s *ListProtectedKnowledgeBaseAssetsResponseBodyItemsChunkConfiguration) GetMaxChunkSize() *int32 {
	return s.MaxChunkSize
}

func (s *ListProtectedKnowledgeBaseAssetsResponseBodyItemsChunkConfiguration) GetOverlapSize() *int32 {
	return s.OverlapSize
}

func (s *ListProtectedKnowledgeBaseAssetsResponseBodyItemsChunkConfiguration) GetPreprocessRules() *ListProtectedKnowledgeBaseAssetsResponseBodyItemsChunkConfigurationPreprocessRules {
	return s.PreprocessRules
}

func (s *ListProtectedKnowledgeBaseAssetsResponseBodyItemsChunkConfiguration) GetSeparator() *string {
	return s.Separator
}

func (s *ListProtectedKnowledgeBaseAssetsResponseBodyItemsChunkConfiguration) GetStrategy() *string {
	return s.Strategy
}

func (s *ListProtectedKnowledgeBaseAssetsResponseBodyItemsChunkConfiguration) SetHeadingLevel(v int32) *ListProtectedKnowledgeBaseAssetsResponseBodyItemsChunkConfiguration {
	s.HeadingLevel = &v
	return s
}

func (s *ListProtectedKnowledgeBaseAssetsResponseBodyItemsChunkConfiguration) SetMaxChunkSize(v int32) *ListProtectedKnowledgeBaseAssetsResponseBodyItemsChunkConfiguration {
	s.MaxChunkSize = &v
	return s
}

func (s *ListProtectedKnowledgeBaseAssetsResponseBodyItemsChunkConfiguration) SetOverlapSize(v int32) *ListProtectedKnowledgeBaseAssetsResponseBodyItemsChunkConfiguration {
	s.OverlapSize = &v
	return s
}

func (s *ListProtectedKnowledgeBaseAssetsResponseBodyItemsChunkConfiguration) SetPreprocessRules(v *ListProtectedKnowledgeBaseAssetsResponseBodyItemsChunkConfigurationPreprocessRules) *ListProtectedKnowledgeBaseAssetsResponseBodyItemsChunkConfiguration {
	s.PreprocessRules = v
	return s
}

func (s *ListProtectedKnowledgeBaseAssetsResponseBodyItemsChunkConfiguration) SetSeparator(v string) *ListProtectedKnowledgeBaseAssetsResponseBodyItemsChunkConfiguration {
	s.Separator = &v
	return s
}

func (s *ListProtectedKnowledgeBaseAssetsResponseBodyItemsChunkConfiguration) SetStrategy(v string) *ListProtectedKnowledgeBaseAssetsResponseBodyItemsChunkConfiguration {
	s.Strategy = &v
	return s
}

func (s *ListProtectedKnowledgeBaseAssetsResponseBodyItemsChunkConfiguration) Validate() error {
	if s.PreprocessRules != nil {
		if err := s.PreprocessRules.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListProtectedKnowledgeBaseAssetsResponseBodyItemsChunkConfigurationPreprocessRules struct {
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

func (s ListProtectedKnowledgeBaseAssetsResponseBodyItemsChunkConfigurationPreprocessRules) String() string {
	return dara.Prettify(s)
}

func (s ListProtectedKnowledgeBaseAssetsResponseBodyItemsChunkConfigurationPreprocessRules) GoString() string {
	return s.String()
}

func (s *ListProtectedKnowledgeBaseAssetsResponseBodyItemsChunkConfigurationPreprocessRules) GetRemoveUrlsAndEmails() *bool {
	return s.RemoveUrlsAndEmails
}

func (s *ListProtectedKnowledgeBaseAssetsResponseBodyItemsChunkConfigurationPreprocessRules) GetReplaceConsecutiveWhitespace() *bool {
	return s.ReplaceConsecutiveWhitespace
}

func (s *ListProtectedKnowledgeBaseAssetsResponseBodyItemsChunkConfigurationPreprocessRules) SetRemoveUrlsAndEmails(v bool) *ListProtectedKnowledgeBaseAssetsResponseBodyItemsChunkConfigurationPreprocessRules {
	s.RemoveUrlsAndEmails = &v
	return s
}

func (s *ListProtectedKnowledgeBaseAssetsResponseBodyItemsChunkConfigurationPreprocessRules) SetReplaceConsecutiveWhitespace(v bool) *ListProtectedKnowledgeBaseAssetsResponseBodyItemsChunkConfigurationPreprocessRules {
	s.ReplaceConsecutiveWhitespace = &v
	return s
}

func (s *ListProtectedKnowledgeBaseAssetsResponseBodyItemsChunkConfigurationPreprocessRules) Validate() error {
	return dara.Validate(s)
}

type ListProtectedKnowledgeBaseAssetsResponseBodyItemsLastError struct {
	// The stable product error code. It does not return internal task identifiers, stacks, or storage addresses.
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

func (s ListProtectedKnowledgeBaseAssetsResponseBodyItemsLastError) String() string {
	return dara.Prettify(s)
}

func (s ListProtectedKnowledgeBaseAssetsResponseBodyItemsLastError) GoString() string {
	return s.String()
}

func (s *ListProtectedKnowledgeBaseAssetsResponseBodyItemsLastError) GetCode() *string {
	return s.Code
}

func (s *ListProtectedKnowledgeBaseAssetsResponseBodyItemsLastError) GetMessage() *string {
	return s.Message
}

func (s *ListProtectedKnowledgeBaseAssetsResponseBodyItemsLastError) SetCode(v string) *ListProtectedKnowledgeBaseAssetsResponseBodyItemsLastError {
	s.Code = &v
	return s
}

func (s *ListProtectedKnowledgeBaseAssetsResponseBodyItemsLastError) SetMessage(v string) *ListProtectedKnowledgeBaseAssetsResponseBodyItemsLastError {
	s.Message = &v
	return s
}

func (s *ListProtectedKnowledgeBaseAssetsResponseBodyItemsLastError) Validate() error {
	return dara.Validate(s)
}

type ListProtectedKnowledgeBaseAssetsResponseBodyItemsMetadata struct {
	// The field name declared in metadataSchema. It must be unique within the same request. Fixed value and system variable fields are generated by the server and cannot be overwritten by customers.
	//
	// This parameter is required.
	//
	// example:
	//
	// department
	Key *string `json:"key,omitempty" xml:"key,omitempty"`
	// The string parsed according to the schema type. If omitted or empty during upload, it indicates that no value is assigned and it is filled by the schema. If omitted, null, or an empty string in UpdateAsset, it indicates that the key is deleted, and unsubmitted keys remain unchanged. DATETIME accepts ISO 8601 with time zone, yyyy-MM-dd HH:mm:ss, or yyyy-MM-dd.
	//
	// example:
	//
	// engineering
	Value *string `json:"value,omitempty" xml:"value,omitempty"`
}

func (s ListProtectedKnowledgeBaseAssetsResponseBodyItemsMetadata) String() string {
	return dara.Prettify(s)
}

func (s ListProtectedKnowledgeBaseAssetsResponseBodyItemsMetadata) GoString() string {
	return s.String()
}

func (s *ListProtectedKnowledgeBaseAssetsResponseBodyItemsMetadata) GetKey() *string {
	return s.Key
}

func (s *ListProtectedKnowledgeBaseAssetsResponseBodyItemsMetadata) GetValue() *string {
	return s.Value
}

func (s *ListProtectedKnowledgeBaseAssetsResponseBodyItemsMetadata) SetKey(v string) *ListProtectedKnowledgeBaseAssetsResponseBodyItemsMetadata {
	s.Key = &v
	return s
}

func (s *ListProtectedKnowledgeBaseAssetsResponseBodyItemsMetadata) SetValue(v string) *ListProtectedKnowledgeBaseAssetsResponseBodyItemsMetadata {
	s.Value = &v
	return s
}

func (s *ListProtectedKnowledgeBaseAssetsResponseBodyItemsMetadata) Validate() error {
	return dara.Validate(s)
}

// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAssetsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *ListAssetsResponseBody
	GetCode() *string
	SetHttpStatusCode(v int32) *ListAssetsResponseBody
	GetHttpStatusCode() *int32
	SetItems(v []*ListAssetsResponseBodyItems) *ListAssetsResponseBody
	GetItems() []*ListAssetsResponseBodyItems
	SetMaxResults(v int32) *ListAssetsResponseBody
	GetMaxResults() *int32
	SetMessage(v string) *ListAssetsResponseBody
	GetMessage() *string
	SetNextToken(v string) *ListAssetsResponseBody
	GetNextToken() *string
	SetRequestId(v string) *ListAssetsResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *ListAssetsResponseBody
	GetSuccess() *bool
	SetTotalCount(v int64) *ListAssetsResponseBody
	GetTotalCount() *int64
}

type ListAssetsResponseBody struct {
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
	// The asset details on the current page, sorted in descending order by the most recent upload acceptance time and assetId. Asynchronous index updates may cause a brief delay in sorting after new uploads or overwrites.
	Items []*ListAssetsResponseBodyItems `json:"items,omitempty" xml:"items,omitempty" type:"Repeated"`
	// The pagination size used for the current request.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The description of the masked result.
	//
	// example:
	//
	// success
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// Pass this value as is to continue pagination. If this value is empty, pagination ends. Do not use totalCount to determine the next page. Cross-page snapshots are not guaranteed during concurrent uploads, overwrites, deletions, or status changes.
	//
	// example:
	//
	// opaque-next-token
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	// The request tracking ID.
	//
	// example:
	//
	// 01A00000-0000-0000-0000-000000000001
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// Indicates whether the request is successful.
	Success *bool `json:"success,omitempty" xml:"success,omitempty"`
	// The number of undeleted assets that meet the file name prefix and status filter conditions of the current request. This count is cached for 60 seconds based on the resource scope and filter conditions, and may be briefly stale. The first request after a cold cache or expiration triggers a synchronous scan to count assets. Concurrent scans do not guarantee transactional snapshots or exact consistency with the current page. This value cannot be used for quota verification or to determine the next page.
	//
	// example:
	//
	// 120
	TotalCount *int64 `json:"totalCount,omitempty" xml:"totalCount,omitempty"`
}

func (s ListAssetsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListAssetsResponseBody) GoString() string {
	return s.String()
}

func (s *ListAssetsResponseBody) GetCode() *string {
	return s.Code
}

func (s *ListAssetsResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *ListAssetsResponseBody) GetItems() []*ListAssetsResponseBodyItems {
	return s.Items
}

func (s *ListAssetsResponseBody) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListAssetsResponseBody) GetMessage() *string {
	return s.Message
}

func (s *ListAssetsResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *ListAssetsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListAssetsResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *ListAssetsResponseBody) GetTotalCount() *int64 {
	return s.TotalCount
}

func (s *ListAssetsResponseBody) SetCode(v string) *ListAssetsResponseBody {
	s.Code = &v
	return s
}

func (s *ListAssetsResponseBody) SetHttpStatusCode(v int32) *ListAssetsResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *ListAssetsResponseBody) SetItems(v []*ListAssetsResponseBodyItems) *ListAssetsResponseBody {
	s.Items = v
	return s
}

func (s *ListAssetsResponseBody) SetMaxResults(v int32) *ListAssetsResponseBody {
	s.MaxResults = &v
	return s
}

func (s *ListAssetsResponseBody) SetMessage(v string) *ListAssetsResponseBody {
	s.Message = &v
	return s
}

func (s *ListAssetsResponseBody) SetNextToken(v string) *ListAssetsResponseBody {
	s.NextToken = &v
	return s
}

func (s *ListAssetsResponseBody) SetRequestId(v string) *ListAssetsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListAssetsResponseBody) SetSuccess(v bool) *ListAssetsResponseBody {
	s.Success = &v
	return s
}

func (s *ListAssetsResponseBody) SetTotalCount(v int64) *ListAssetsResponseBody {
	s.TotalCount = &v
	return s
}

func (s *ListAssetsResponseBody) Validate() error {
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

type ListAssetsResponseBodyItems struct {
	// The stable ID of the asset. You can specify this ID when creating an asset. If assetId is not specified but clientToken is provided, the platform stably derives the ID based on the resource scope and clientToken. If neither is provided, a new asset is created for each request. Setting overwrite=true allows you to register a new upload session for the same asset, and the previously published version continues to be used until the new result is published.
	//
	// example:
	//
	// asset-001
	AssetId *string `json:"assetId,omitempty" xml:"assetId,omitempty"`
	// The effective chunk configuration used for processing this asset. Explicitly uploaded configurations take precedence over the default knowledge base configurations. Subsequent modifications to the knowledge base configuration do not change this snapshot.
	ChunkConfiguration *ListAssetsResponseBodyItemsChunkConfiguration `json:"chunkConfiguration,omitempty" xml:"chunkConfiguration,omitempty" type:"Struct"`
	// The total number of chunks in the currently published result. This value is 0 before the first publication. During rechunking or editing, this value still reflects the published result.
	//
	// example:
	//
	// 20
	ChunkCount *int32 `json:"chunkCount,omitempty" xml:"chunkCount,omitempty"`
	// The MIME type of the uploaded original file for this asset.
	//
	// example:
	//
	// application/pdf
	ContentType *string `json:"contentType,omitempty" xml:"contentType,omitempty"`
	// The time in ISO 8601 UTC format.
	//
	// example:
	//
	// 2026-10-27T02:00:00Z
	CreatedAt *string `json:"createdAt,omitempty" xml:"createdAt,omitempty"`
	// If disabled, the asset does not participate in regular viewing, retrieval, and downloading. Management APIs are still controlled by management permissions.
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
	// The masked error for the current upload or processing. It does not contain internal credentials, paths, or run IDs.
	LastError *ListAssetsResponseBodyItemsLastError `json:"lastError,omitempty" xml:"lastError,omitempty" type:"Struct"`
	// The complete list of effective metadata key-value pairs, including constants and system variables. Patches involving retrieval projections do not overwrite previous effective values until new results are published.
	//
	// example:
	//
	// [{"key":"department","value":"engineering"}]
	Metadata []*ListAssetsResponseBodyItemsMetadata `json:"metadata,omitempty" xml:"metadata,omitempty" type:"Repeated"`
	// The default name is the uploaded file name. You can modify the display name by calling UpdateAsset.
	//
	// example:
	//
	// guide.pdf
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// Indicates whether a published version exists and the asset is neither disabled nor deleted. This value may still be true if rechunking or editing fails, and is false if the first processing fails.
	//
	// example:
	//
	// true
	PublishedResultAvailable *bool `json:"publishedResultAvailable,omitempty" xml:"publishedResultAvailable,omitempty"`
	// The size of the current original file in bytes. This value is not returned before the upload is confirmed. After confirmation, the actual size verified by the OSS HEAD request is returned.
	//
	// example:
	//
	// 102400
	SizeBytes *int64 `json:"sizeBytes,omitempty" xml:"sizeBytes,omitempty"`
	// The last modification time of the source file in UTC epoch milliseconds. This value is not returned if it is not provided.
	//
	// example:
	//
	// 1793066400000
	SourceModifiedTime *int64 `json:"sourceModifiedTime,omitempty" xml:"sourceModifiedTime,omitempty"`
	// The import channel of the asset, such as UPLOAD or OSS. This value is recorded by the platform based on the trusted access path and is not used to grant access permissions.
	//
	// example:
	//
	// UPLOAD
	SourceType *string `json:"sourceType,omitempty" xml:"sourceType,omitempty"`
	// The URI of the original source. This value is used only for tracing. It does not authorize downloads or trigger server-side fetching.
	//
	// example:
	//
	// oss://source-bucket/path/guide.pdf
	SourceUri *string `json:"sourceUri,omitempty" xml:"sourceUri,omitempty"`
	// The current upload or processing status of the document. Uploads, rebuilds, and chunk body edits are polled through GetAsset. PENDING indicates waiting for processing, PROCESSING indicates processing in progress, COMPLETED indicates successful publication, and FAILED indicates final failure with lastError returned. This status does not represent the result of a specific historical request. No readable result is available if the first processing fails. During overwrite uploads, rebuilds, or edits, and after failures, the published result remains readable if the enabled and deletion statuses allow it.
	//
	// example:
	//
	// PROCESSING
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The time in ISO 8601 UTC format.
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

func (s ListAssetsResponseBodyItems) String() string {
	return dara.Prettify(s)
}

func (s ListAssetsResponseBodyItems) GoString() string {
	return s.String()
}

func (s *ListAssetsResponseBodyItems) GetAssetId() *string {
	return s.AssetId
}

func (s *ListAssetsResponseBodyItems) GetChunkConfiguration() *ListAssetsResponseBodyItemsChunkConfiguration {
	return s.ChunkConfiguration
}

func (s *ListAssetsResponseBodyItems) GetChunkCount() *int32 {
	return s.ChunkCount
}

func (s *ListAssetsResponseBodyItems) GetContentType() *string {
	return s.ContentType
}

func (s *ListAssetsResponseBodyItems) GetCreatedAt() *string {
	return s.CreatedAt
}

func (s *ListAssetsResponseBodyItems) GetEnabled() *bool {
	return s.Enabled
}

func (s *ListAssetsResponseBodyItems) GetFileName() *string {
	return s.FileName
}

func (s *ListAssetsResponseBodyItems) GetKnowledgeBaseId() *string {
	return s.KnowledgeBaseId
}

func (s *ListAssetsResponseBodyItems) GetLastError() *ListAssetsResponseBodyItemsLastError {
	return s.LastError
}

func (s *ListAssetsResponseBodyItems) GetMetadata() []*ListAssetsResponseBodyItemsMetadata {
	return s.Metadata
}

func (s *ListAssetsResponseBodyItems) GetName() *string {
	return s.Name
}

func (s *ListAssetsResponseBodyItems) GetPublishedResultAvailable() *bool {
	return s.PublishedResultAvailable
}

func (s *ListAssetsResponseBodyItems) GetSizeBytes() *int64 {
	return s.SizeBytes
}

func (s *ListAssetsResponseBodyItems) GetSourceModifiedTime() *int64 {
	return s.SourceModifiedTime
}

func (s *ListAssetsResponseBodyItems) GetSourceType() *string {
	return s.SourceType
}

func (s *ListAssetsResponseBodyItems) GetSourceUri() *string {
	return s.SourceUri
}

func (s *ListAssetsResponseBodyItems) GetStatus() *string {
	return s.Status
}

func (s *ListAssetsResponseBodyItems) GetUpdatedAt() *string {
	return s.UpdatedAt
}

func (s *ListAssetsResponseBodyItems) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *ListAssetsResponseBodyItems) SetAssetId(v string) *ListAssetsResponseBodyItems {
	s.AssetId = &v
	return s
}

func (s *ListAssetsResponseBodyItems) SetChunkConfiguration(v *ListAssetsResponseBodyItemsChunkConfiguration) *ListAssetsResponseBodyItems {
	s.ChunkConfiguration = v
	return s
}

func (s *ListAssetsResponseBodyItems) SetChunkCount(v int32) *ListAssetsResponseBodyItems {
	s.ChunkCount = &v
	return s
}

func (s *ListAssetsResponseBodyItems) SetContentType(v string) *ListAssetsResponseBodyItems {
	s.ContentType = &v
	return s
}

func (s *ListAssetsResponseBodyItems) SetCreatedAt(v string) *ListAssetsResponseBodyItems {
	s.CreatedAt = &v
	return s
}

func (s *ListAssetsResponseBodyItems) SetEnabled(v bool) *ListAssetsResponseBodyItems {
	s.Enabled = &v
	return s
}

func (s *ListAssetsResponseBodyItems) SetFileName(v string) *ListAssetsResponseBodyItems {
	s.FileName = &v
	return s
}

func (s *ListAssetsResponseBodyItems) SetKnowledgeBaseId(v string) *ListAssetsResponseBodyItems {
	s.KnowledgeBaseId = &v
	return s
}

func (s *ListAssetsResponseBodyItems) SetLastError(v *ListAssetsResponseBodyItemsLastError) *ListAssetsResponseBodyItems {
	s.LastError = v
	return s
}

func (s *ListAssetsResponseBodyItems) SetMetadata(v []*ListAssetsResponseBodyItemsMetadata) *ListAssetsResponseBodyItems {
	s.Metadata = v
	return s
}

func (s *ListAssetsResponseBodyItems) SetName(v string) *ListAssetsResponseBodyItems {
	s.Name = &v
	return s
}

func (s *ListAssetsResponseBodyItems) SetPublishedResultAvailable(v bool) *ListAssetsResponseBodyItems {
	s.PublishedResultAvailable = &v
	return s
}

func (s *ListAssetsResponseBodyItems) SetSizeBytes(v int64) *ListAssetsResponseBodyItems {
	s.SizeBytes = &v
	return s
}

func (s *ListAssetsResponseBodyItems) SetSourceModifiedTime(v int64) *ListAssetsResponseBodyItems {
	s.SourceModifiedTime = &v
	return s
}

func (s *ListAssetsResponseBodyItems) SetSourceType(v string) *ListAssetsResponseBodyItems {
	s.SourceType = &v
	return s
}

func (s *ListAssetsResponseBodyItems) SetSourceUri(v string) *ListAssetsResponseBodyItems {
	s.SourceUri = &v
	return s
}

func (s *ListAssetsResponseBodyItems) SetStatus(v string) *ListAssetsResponseBodyItems {
	s.Status = &v
	return s
}

func (s *ListAssetsResponseBodyItems) SetUpdatedAt(v string) *ListAssetsResponseBodyItems {
	s.UpdatedAt = &v
	return s
}

func (s *ListAssetsResponseBodyItems) SetWorkspaceId(v string) *ListAssetsResponseBodyItems {
	s.WorkspaceId = &v
	return s
}

func (s *ListAssetsResponseBodyItems) Validate() error {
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

type ListAssetsResponseBodyItemsChunkConfiguration struct {
	// This parameter is required when the strategy is BY_HEADING, and the value ranges from 1 to 6. Headings at or above this level are used as boundaries. Deeper headings are kept in the body text. Overlong sections fall back to paragraph or sentence splitting. Documents without headings fall back to intelligent splitting. This parameter is ignored for other strategies and is validated by the backend based on the strategy.
	//
	// example:
	//
	// 2
	HeadingLevel *int32 `json:"headingLevel,omitempty" xml:"headingLevel,omitempty"`
	// The value ranges from 1 to 6000 characters, following the character length standard of EB, not the number of tokens. If omitted, the server default value is used.
	//
	// example:
	//
	// 512
	MaxChunkSize *int32 `json:"maxChunkSize,omitempty" xml:"maxChunkSize,omitempty"`
	// This parameter takes effect only when the strategy is BY_LENGTH. The unit is characters, and the default value is 0. The valid value must be greater than or equal to 0 and less than the effective maxChunkSize. The total length after overlapping must not exceed the maximum chunk size. This parameter is ignored for other strategies and is validated by the backend based on the strategy.
	//
	// example:
	//
	// 40
	OverlapSize *int32 `json:"overlapSize,omitempty" xml:"overlapSize,omitempty"`
	// The text preprocessing rules applied before splitting.
	PreprocessRules *ListAssetsResponseBodyItemsChunkConfigurationPreprocessRules `json:"preprocessRules,omitempty" xml:"preprocessRules,omitempty" type:"Struct"`
	// This parameter is required and cannot be empty when the strategy is BY_SEPARATOR. It matches the literal string as a whole without using regular expressions. This parameter is ignored for other strategies.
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

func (s ListAssetsResponseBodyItemsChunkConfiguration) String() string {
	return dara.Prettify(s)
}

func (s ListAssetsResponseBodyItemsChunkConfiguration) GoString() string {
	return s.String()
}

func (s *ListAssetsResponseBodyItemsChunkConfiguration) GetHeadingLevel() *int32 {
	return s.HeadingLevel
}

func (s *ListAssetsResponseBodyItemsChunkConfiguration) GetMaxChunkSize() *int32 {
	return s.MaxChunkSize
}

func (s *ListAssetsResponseBodyItemsChunkConfiguration) GetOverlapSize() *int32 {
	return s.OverlapSize
}

func (s *ListAssetsResponseBodyItemsChunkConfiguration) GetPreprocessRules() *ListAssetsResponseBodyItemsChunkConfigurationPreprocessRules {
	return s.PreprocessRules
}

func (s *ListAssetsResponseBodyItemsChunkConfiguration) GetSeparator() *string {
	return s.Separator
}

func (s *ListAssetsResponseBodyItemsChunkConfiguration) GetStrategy() *string {
	return s.Strategy
}

func (s *ListAssetsResponseBodyItemsChunkConfiguration) SetHeadingLevel(v int32) *ListAssetsResponseBodyItemsChunkConfiguration {
	s.HeadingLevel = &v
	return s
}

func (s *ListAssetsResponseBodyItemsChunkConfiguration) SetMaxChunkSize(v int32) *ListAssetsResponseBodyItemsChunkConfiguration {
	s.MaxChunkSize = &v
	return s
}

func (s *ListAssetsResponseBodyItemsChunkConfiguration) SetOverlapSize(v int32) *ListAssetsResponseBodyItemsChunkConfiguration {
	s.OverlapSize = &v
	return s
}

func (s *ListAssetsResponseBodyItemsChunkConfiguration) SetPreprocessRules(v *ListAssetsResponseBodyItemsChunkConfigurationPreprocessRules) *ListAssetsResponseBodyItemsChunkConfiguration {
	s.PreprocessRules = v
	return s
}

func (s *ListAssetsResponseBodyItemsChunkConfiguration) SetSeparator(v string) *ListAssetsResponseBodyItemsChunkConfiguration {
	s.Separator = &v
	return s
}

func (s *ListAssetsResponseBodyItemsChunkConfiguration) SetStrategy(v string) *ListAssetsResponseBodyItemsChunkConfiguration {
	s.Strategy = &v
	return s
}

func (s *ListAssetsResponseBodyItemsChunkConfiguration) Validate() error {
	if s.PreprocessRules != nil {
		if err := s.PreprocessRules.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListAssetsResponseBodyItemsChunkConfigurationPreprocessRules struct {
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

func (s ListAssetsResponseBodyItemsChunkConfigurationPreprocessRules) String() string {
	return dara.Prettify(s)
}

func (s ListAssetsResponseBodyItemsChunkConfigurationPreprocessRules) GoString() string {
	return s.String()
}

func (s *ListAssetsResponseBodyItemsChunkConfigurationPreprocessRules) GetRemoveUrlsAndEmails() *bool {
	return s.RemoveUrlsAndEmails
}

func (s *ListAssetsResponseBodyItemsChunkConfigurationPreprocessRules) GetReplaceConsecutiveWhitespace() *bool {
	return s.ReplaceConsecutiveWhitespace
}

func (s *ListAssetsResponseBodyItemsChunkConfigurationPreprocessRules) SetRemoveUrlsAndEmails(v bool) *ListAssetsResponseBodyItemsChunkConfigurationPreprocessRules {
	s.RemoveUrlsAndEmails = &v
	return s
}

func (s *ListAssetsResponseBodyItemsChunkConfigurationPreprocessRules) SetReplaceConsecutiveWhitespace(v bool) *ListAssetsResponseBodyItemsChunkConfigurationPreprocessRules {
	s.ReplaceConsecutiveWhitespace = &v
	return s
}

func (s *ListAssetsResponseBodyItemsChunkConfigurationPreprocessRules) Validate() error {
	return dara.Validate(s)
}

type ListAssetsResponseBodyItemsLastError struct {
	// The stable product error code. It does not return internal task IDs, stack traces, or storage addresses.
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

func (s ListAssetsResponseBodyItemsLastError) String() string {
	return dara.Prettify(s)
}

func (s ListAssetsResponseBodyItemsLastError) GoString() string {
	return s.String()
}

func (s *ListAssetsResponseBodyItemsLastError) GetCode() *string {
	return s.Code
}

func (s *ListAssetsResponseBodyItemsLastError) GetMessage() *string {
	return s.Message
}

func (s *ListAssetsResponseBodyItemsLastError) SetCode(v string) *ListAssetsResponseBodyItemsLastError {
	s.Code = &v
	return s
}

func (s *ListAssetsResponseBodyItemsLastError) SetMessage(v string) *ListAssetsResponseBodyItemsLastError {
	s.Message = &v
	return s
}

func (s *ListAssetsResponseBodyItemsLastError) Validate() error {
	return dara.Validate(s)
}

type ListAssetsResponseBodyItemsMetadata struct {
	// The name of the field declared in metadataSchema. It must not be duplicated within the same request. Fixed values and system variable fields are generated by the server and cannot be overwritten by clients.
	//
	// This parameter is required.
	//
	// example:
	//
	// department
	Key *string `json:"key,omitempty" xml:"key,omitempty"`
	// The string parsed based on the schema type. Omitting this field or providing an empty value during upload indicates that no value is assigned, and the schema provides the default value. In UpdateAsset, omitting this field, setting it to null, or providing an empty string deletes the key, while unsubmitted keys remain unchanged. For the DATETIME type, ISO 8601 format with a time zone, yyyy-MM-dd HH:mm:ss, or yyyy-MM-dd is accepted.
	//
	// example:
	//
	// engineering
	Value *string `json:"value,omitempty" xml:"value,omitempty"`
}

func (s ListAssetsResponseBodyItemsMetadata) String() string {
	return dara.Prettify(s)
}

func (s ListAssetsResponseBodyItemsMetadata) GoString() string {
	return s.String()
}

func (s *ListAssetsResponseBodyItemsMetadata) GetKey() *string {
	return s.Key
}

func (s *ListAssetsResponseBodyItemsMetadata) GetValue() *string {
	return s.Value
}

func (s *ListAssetsResponseBodyItemsMetadata) SetKey(v string) *ListAssetsResponseBodyItemsMetadata {
	s.Key = &v
	return s
}

func (s *ListAssetsResponseBodyItemsMetadata) SetValue(v string) *ListAssetsResponseBodyItemsMetadata {
	s.Value = &v
	return s
}

func (s *ListAssetsResponseBodyItemsMetadata) Validate() error {
	return dara.Validate(s)
}

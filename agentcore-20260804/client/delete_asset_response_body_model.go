// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteAssetResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *DeleteAssetResponseBody
	GetCode() *string
	SetData(v *DeleteAssetResponseBodyData) *DeleteAssetResponseBody
	GetData() *DeleteAssetResponseBodyData
	SetHttpStatusCode(v int32) *DeleteAssetResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *DeleteAssetResponseBody
	GetMessage() *string
	SetRequestId(v string) *DeleteAssetResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *DeleteAssetResponseBody
	GetSuccess() *bool
}

type DeleteAssetResponseBody struct {
	// The stable result code.
	//
	// example:
	//
	// SUCCESS
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The asset details and asynchronous cleanup status after a tombstone is written. Repeated deletions return the current details. A returned response does not indicate that the physical data has been cleaned up.
	Data *DeleteAssetResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The actual HTTP status code.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"httpStatusCode,omitempty" xml:"httpStatusCode,omitempty"`
	// The description of the masked result.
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

func (s DeleteAssetResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DeleteAssetResponseBody) GoString() string {
	return s.String()
}

func (s *DeleteAssetResponseBody) GetCode() *string {
	return s.Code
}

func (s *DeleteAssetResponseBody) GetData() *DeleteAssetResponseBodyData {
	return s.Data
}

func (s *DeleteAssetResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *DeleteAssetResponseBody) GetMessage() *string {
	return s.Message
}

func (s *DeleteAssetResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DeleteAssetResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DeleteAssetResponseBody) SetCode(v string) *DeleteAssetResponseBody {
	s.Code = &v
	return s
}

func (s *DeleteAssetResponseBody) SetData(v *DeleteAssetResponseBodyData) *DeleteAssetResponseBody {
	s.Data = v
	return s
}

func (s *DeleteAssetResponseBody) SetHttpStatusCode(v int32) *DeleteAssetResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *DeleteAssetResponseBody) SetMessage(v string) *DeleteAssetResponseBody {
	s.Message = &v
	return s
}

func (s *DeleteAssetResponseBody) SetRequestId(v string) *DeleteAssetResponseBody {
	s.RequestId = &v
	return s
}

func (s *DeleteAssetResponseBody) SetSuccess(v bool) *DeleteAssetResponseBody {
	s.Success = &v
	return s
}

func (s *DeleteAssetResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DeleteAssetResponseBodyData struct {
	// The stable ID of the asset. You can specify this ID when creating an asset. If assetId is not specified but clientToken is provided, the platform stably derives the ID based on the resource scope and clientToken. If neither is provided, a new asset is created for each request. If overwrite is set to true, a new upload session can be registered for the same asset, and the previously published version continues to be used until the new result is published.
	//
	// example:
	//
	// asset-001
	AssetId *string `json:"assetId,omitempty" xml:"assetId,omitempty"`
	// The effective chunk configuration used for the current asset processing. Explicitly uploaded configurations take precedence over the default values of the knowledge base. Subsequent modifications to the knowledge base configuration do not change this snapshot.
	ChunkConfiguration *DeleteAssetResponseBodyDataChunkConfiguration `json:"chunkConfiguration,omitempty" xml:"chunkConfiguration,omitempty" type:"Struct"`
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
	// Specifies whether the asset is enabled. If disabled, the asset does not participate in regular viewing, retrieval, and downloading. Management APIs are still controlled by management permissions.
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
	// The masked error of the current upload or processing. This error does not contain internal credentials, paths, or run IDs.
	LastError *DeleteAssetResponseBodyDataLastError `json:"lastError,omitempty" xml:"lastError,omitempty" type:"Struct"`
	// The complete list of effective metadata key-value pairs, including constants and system variable results. Patches related to retrieval projection do not overwrite old effective values before a new result is published.
	//
	// example:
	//
	// [{"key":"department","value":"engineering"}]
	Metadata []*DeleteAssetResponseBodyDataMetadata `json:"metadata,omitempty" xml:"metadata,omitempty" type:"Repeated"`
	// The display name of the asset. By default, the uploaded file name is used. You can call the UpdateAsset operation to modify the display name.
	//
	// example:
	//
	// guide.pdf
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// Indicates whether the published result is available. The value is true if a published version exists and the asset is neither disabled nor deleted. The value may still be true if re-chunking or editing fails, and is false if the first processing fails.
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
	// The last modification time of the source file in UTC epoch milliseconds. This parameter is not returned if the time is not provided.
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
	// The URI of the original file source. This URI is used only for tracing. It does not grant download permissions or trigger server-side fetching.
	//
	// example:
	//
	// oss://source-bucket/path/guide.pdf
	SourceUri *string `json:"sourceUri,omitempty" xml:"sourceUri,omitempty"`
	// The current upload or processing status of the document. Upload, rebuild, and chunk body editing are all polled by using GetAsset. PENDING indicates waiting for processing, PROCESSING indicates processing, COMPLETED indicates that the publication is complete, and FAILED indicates that the final processing failed and lastError is returned. This status does not indicate the result of a historical request. No readable result is available if the first processing fails. During overwrite upload, rebuild, or editing, and after a failure, the published result remains readable if the enabled and deleted statuses allow it.
	//
	// example:
	//
	// DELETING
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

func (s DeleteAssetResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s DeleteAssetResponseBodyData) GoString() string {
	return s.String()
}

func (s *DeleteAssetResponseBodyData) GetAssetId() *string {
	return s.AssetId
}

func (s *DeleteAssetResponseBodyData) GetChunkConfiguration() *DeleteAssetResponseBodyDataChunkConfiguration {
	return s.ChunkConfiguration
}

func (s *DeleteAssetResponseBodyData) GetChunkCount() *int32 {
	return s.ChunkCount
}

func (s *DeleteAssetResponseBodyData) GetContentType() *string {
	return s.ContentType
}

func (s *DeleteAssetResponseBodyData) GetCreatedAt() *string {
	return s.CreatedAt
}

func (s *DeleteAssetResponseBodyData) GetEnabled() *bool {
	return s.Enabled
}

func (s *DeleteAssetResponseBodyData) GetFileName() *string {
	return s.FileName
}

func (s *DeleteAssetResponseBodyData) GetKnowledgeBaseId() *string {
	return s.KnowledgeBaseId
}

func (s *DeleteAssetResponseBodyData) GetLastError() *DeleteAssetResponseBodyDataLastError {
	return s.LastError
}

func (s *DeleteAssetResponseBodyData) GetMetadata() []*DeleteAssetResponseBodyDataMetadata {
	return s.Metadata
}

func (s *DeleteAssetResponseBodyData) GetName() *string {
	return s.Name
}

func (s *DeleteAssetResponseBodyData) GetPublishedResultAvailable() *bool {
	return s.PublishedResultAvailable
}

func (s *DeleteAssetResponseBodyData) GetSizeBytes() *int64 {
	return s.SizeBytes
}

func (s *DeleteAssetResponseBodyData) GetSourceModifiedTime() *int64 {
	return s.SourceModifiedTime
}

func (s *DeleteAssetResponseBodyData) GetSourceType() *string {
	return s.SourceType
}

func (s *DeleteAssetResponseBodyData) GetSourceUri() *string {
	return s.SourceUri
}

func (s *DeleteAssetResponseBodyData) GetStatus() *string {
	return s.Status
}

func (s *DeleteAssetResponseBodyData) GetUpdatedAt() *string {
	return s.UpdatedAt
}

func (s *DeleteAssetResponseBodyData) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *DeleteAssetResponseBodyData) SetAssetId(v string) *DeleteAssetResponseBodyData {
	s.AssetId = &v
	return s
}

func (s *DeleteAssetResponseBodyData) SetChunkConfiguration(v *DeleteAssetResponseBodyDataChunkConfiguration) *DeleteAssetResponseBodyData {
	s.ChunkConfiguration = v
	return s
}

func (s *DeleteAssetResponseBodyData) SetChunkCount(v int32) *DeleteAssetResponseBodyData {
	s.ChunkCount = &v
	return s
}

func (s *DeleteAssetResponseBodyData) SetContentType(v string) *DeleteAssetResponseBodyData {
	s.ContentType = &v
	return s
}

func (s *DeleteAssetResponseBodyData) SetCreatedAt(v string) *DeleteAssetResponseBodyData {
	s.CreatedAt = &v
	return s
}

func (s *DeleteAssetResponseBodyData) SetEnabled(v bool) *DeleteAssetResponseBodyData {
	s.Enabled = &v
	return s
}

func (s *DeleteAssetResponseBodyData) SetFileName(v string) *DeleteAssetResponseBodyData {
	s.FileName = &v
	return s
}

func (s *DeleteAssetResponseBodyData) SetKnowledgeBaseId(v string) *DeleteAssetResponseBodyData {
	s.KnowledgeBaseId = &v
	return s
}

func (s *DeleteAssetResponseBodyData) SetLastError(v *DeleteAssetResponseBodyDataLastError) *DeleteAssetResponseBodyData {
	s.LastError = v
	return s
}

func (s *DeleteAssetResponseBodyData) SetMetadata(v []*DeleteAssetResponseBodyDataMetadata) *DeleteAssetResponseBodyData {
	s.Metadata = v
	return s
}

func (s *DeleteAssetResponseBodyData) SetName(v string) *DeleteAssetResponseBodyData {
	s.Name = &v
	return s
}

func (s *DeleteAssetResponseBodyData) SetPublishedResultAvailable(v bool) *DeleteAssetResponseBodyData {
	s.PublishedResultAvailable = &v
	return s
}

func (s *DeleteAssetResponseBodyData) SetSizeBytes(v int64) *DeleteAssetResponseBodyData {
	s.SizeBytes = &v
	return s
}

func (s *DeleteAssetResponseBodyData) SetSourceModifiedTime(v int64) *DeleteAssetResponseBodyData {
	s.SourceModifiedTime = &v
	return s
}

func (s *DeleteAssetResponseBodyData) SetSourceType(v string) *DeleteAssetResponseBodyData {
	s.SourceType = &v
	return s
}

func (s *DeleteAssetResponseBodyData) SetSourceUri(v string) *DeleteAssetResponseBodyData {
	s.SourceUri = &v
	return s
}

func (s *DeleteAssetResponseBodyData) SetStatus(v string) *DeleteAssetResponseBodyData {
	s.Status = &v
	return s
}

func (s *DeleteAssetResponseBodyData) SetUpdatedAt(v string) *DeleteAssetResponseBodyData {
	s.UpdatedAt = &v
	return s
}

func (s *DeleteAssetResponseBodyData) SetWorkspaceId(v string) *DeleteAssetResponseBodyData {
	s.WorkspaceId = &v
	return s
}

func (s *DeleteAssetResponseBodyData) Validate() error {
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

type DeleteAssetResponseBodyDataChunkConfiguration struct {
	// This parameter is required when the strategy is set to BY_HEADING, and the value ranges from 1 to 6. Headings at or below this level are used as boundaries. Deeper headings are retained in the body text. Overlong sections fall back to paragraph or sentence splitting. Documents without headings fall back to intelligent splitting. This parameter is ignored for other strategies and is verified by the backend based on the strategy.
	//
	// example:
	//
	// 2
	HeadingLevel *int32 `json:"headingLevel,omitempty" xml:"headingLevel,omitempty"`
	// The maximum chunk size, which ranges from 1 to 6,000 characters. This value follows the character length metric of EB and is not the number of tokens. If this parameter is omitted, the server-side default value is used.
	//
	// example:
	//
	// 512
	MaxChunkSize *int32 `json:"maxChunkSize,omitempty" xml:"maxChunkSize,omitempty"`
	// This parameter takes effect only when the strategy is set to BY_LENGTH. The unit is characters, and the default value is 0. A valid value must be greater than or equal to 0 and less than the valid maxChunkSize. The size after overlapping must not exceed the maximum chunk size. This parameter is ignored for other strategies and is verified by the backend based on the strategy.
	//
	// example:
	//
	// 40
	OverlapSize *int32 `json:"overlapSize,omitempty" xml:"overlapSize,omitempty"`
	// The text preprocessing rules before splitting.
	PreprocessRules *DeleteAssetResponseBodyDataChunkConfigurationPreprocessRules `json:"preprocessRules,omitempty" xml:"preprocessRules,omitempty" type:"Struct"`
	// This parameter is required and cannot be empty when the strategy is set to BY_SEPARATOR. The separator is matched as a whole literal string without using regular expressions. This parameter is ignored for other strategies.
	//
	// example:
	//
	// \n\n
	Separator *string `json:"separator,omitempty" xml:"separator,omitempty"`
	// The saved chunking strategy. AUTO indicates automatic chunking, and BY_SEPARATOR indicates chunking by separator. BY_LENGTH and BY_HEADING are returned only for compatibility with historical configurations. Only AUTO and BY_SEPARATOR are accepted when you create or update a configuration in the first phase.
	//
	// This parameter is required.
	//
	// example:
	//
	// AUTO
	Strategy *string `json:"strategy,omitempty" xml:"strategy,omitempty"`
}

func (s DeleteAssetResponseBodyDataChunkConfiguration) String() string {
	return dara.Prettify(s)
}

func (s DeleteAssetResponseBodyDataChunkConfiguration) GoString() string {
	return s.String()
}

func (s *DeleteAssetResponseBodyDataChunkConfiguration) GetHeadingLevel() *int32 {
	return s.HeadingLevel
}

func (s *DeleteAssetResponseBodyDataChunkConfiguration) GetMaxChunkSize() *int32 {
	return s.MaxChunkSize
}

func (s *DeleteAssetResponseBodyDataChunkConfiguration) GetOverlapSize() *int32 {
	return s.OverlapSize
}

func (s *DeleteAssetResponseBodyDataChunkConfiguration) GetPreprocessRules() *DeleteAssetResponseBodyDataChunkConfigurationPreprocessRules {
	return s.PreprocessRules
}

func (s *DeleteAssetResponseBodyDataChunkConfiguration) GetSeparator() *string {
	return s.Separator
}

func (s *DeleteAssetResponseBodyDataChunkConfiguration) GetStrategy() *string {
	return s.Strategy
}

func (s *DeleteAssetResponseBodyDataChunkConfiguration) SetHeadingLevel(v int32) *DeleteAssetResponseBodyDataChunkConfiguration {
	s.HeadingLevel = &v
	return s
}

func (s *DeleteAssetResponseBodyDataChunkConfiguration) SetMaxChunkSize(v int32) *DeleteAssetResponseBodyDataChunkConfiguration {
	s.MaxChunkSize = &v
	return s
}

func (s *DeleteAssetResponseBodyDataChunkConfiguration) SetOverlapSize(v int32) *DeleteAssetResponseBodyDataChunkConfiguration {
	s.OverlapSize = &v
	return s
}

func (s *DeleteAssetResponseBodyDataChunkConfiguration) SetPreprocessRules(v *DeleteAssetResponseBodyDataChunkConfigurationPreprocessRules) *DeleteAssetResponseBodyDataChunkConfiguration {
	s.PreprocessRules = v
	return s
}

func (s *DeleteAssetResponseBodyDataChunkConfiguration) SetSeparator(v string) *DeleteAssetResponseBodyDataChunkConfiguration {
	s.Separator = &v
	return s
}

func (s *DeleteAssetResponseBodyDataChunkConfiguration) SetStrategy(v string) *DeleteAssetResponseBodyDataChunkConfiguration {
	s.Strategy = &v
	return s
}

func (s *DeleteAssetResponseBodyDataChunkConfiguration) Validate() error {
	if s.PreprocessRules != nil {
		if err := s.PreprocessRules.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DeleteAssetResponseBodyDataChunkConfigurationPreprocessRules struct {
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

func (s DeleteAssetResponseBodyDataChunkConfigurationPreprocessRules) String() string {
	return dara.Prettify(s)
}

func (s DeleteAssetResponseBodyDataChunkConfigurationPreprocessRules) GoString() string {
	return s.String()
}

func (s *DeleteAssetResponseBodyDataChunkConfigurationPreprocessRules) GetRemoveUrlsAndEmails() *bool {
	return s.RemoveUrlsAndEmails
}

func (s *DeleteAssetResponseBodyDataChunkConfigurationPreprocessRules) GetReplaceConsecutiveWhitespace() *bool {
	return s.ReplaceConsecutiveWhitespace
}

func (s *DeleteAssetResponseBodyDataChunkConfigurationPreprocessRules) SetRemoveUrlsAndEmails(v bool) *DeleteAssetResponseBodyDataChunkConfigurationPreprocessRules {
	s.RemoveUrlsAndEmails = &v
	return s
}

func (s *DeleteAssetResponseBodyDataChunkConfigurationPreprocessRules) SetReplaceConsecutiveWhitespace(v bool) *DeleteAssetResponseBodyDataChunkConfigurationPreprocessRules {
	s.ReplaceConsecutiveWhitespace = &v
	return s
}

func (s *DeleteAssetResponseBodyDataChunkConfigurationPreprocessRules) Validate() error {
	return dara.Validate(s)
}

type DeleteAssetResponseBodyDataLastError struct {
	// The stable product error code. Internal task IDs, stacks, or storage addresses are not returned.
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

func (s DeleteAssetResponseBodyDataLastError) String() string {
	return dara.Prettify(s)
}

func (s DeleteAssetResponseBodyDataLastError) GoString() string {
	return s.String()
}

func (s *DeleteAssetResponseBodyDataLastError) GetCode() *string {
	return s.Code
}

func (s *DeleteAssetResponseBodyDataLastError) GetMessage() *string {
	return s.Message
}

func (s *DeleteAssetResponseBodyDataLastError) SetCode(v string) *DeleteAssetResponseBodyDataLastError {
	s.Code = &v
	return s
}

func (s *DeleteAssetResponseBodyDataLastError) SetMessage(v string) *DeleteAssetResponseBodyDataLastError {
	s.Message = &v
	return s
}

func (s *DeleteAssetResponseBodyDataLastError) Validate() error {
	return dara.Validate(s)
}

type DeleteAssetResponseBodyDataMetadata struct {
	// The field name declared in metadataSchema. The name must be unique within the same request. Fixed value and system variable fields are generated by the server and cannot be overwritten by customers.
	//
	// This parameter is required.
	//
	// example:
	//
	// department
	Key *string `json:"key,omitempty" xml:"key,omitempty"`
	// The string parsed based on the schema type. If omitted or set to null during upload, no value is assigned and the field is populated by the schema. In the UpdateAsset operation, if the field is omitted, set to null, or set to an empty string, the key is deleted. Unsubmitted keys remain unchanged. For the DATETIME type, accepted formats include ISO 8601 with a time zone, yyyy-MM-dd HH:mm:ss, and yyyy-MM-dd.
	//
	// example:
	//
	// engineering
	Value *string `json:"value,omitempty" xml:"value,omitempty"`
}

func (s DeleteAssetResponseBodyDataMetadata) String() string {
	return dara.Prettify(s)
}

func (s DeleteAssetResponseBodyDataMetadata) GoString() string {
	return s.String()
}

func (s *DeleteAssetResponseBodyDataMetadata) GetKey() *string {
	return s.Key
}

func (s *DeleteAssetResponseBodyDataMetadata) GetValue() *string {
	return s.Value
}

func (s *DeleteAssetResponseBodyDataMetadata) SetKey(v string) *DeleteAssetResponseBodyDataMetadata {
	s.Key = &v
	return s
}

func (s *DeleteAssetResponseBodyDataMetadata) SetValue(v string) *DeleteAssetResponseBodyDataMetadata {
	s.Value = &v
	return s
}

func (s *DeleteAssetResponseBodyDataMetadata) Validate() error {
	return dara.Validate(s)
}

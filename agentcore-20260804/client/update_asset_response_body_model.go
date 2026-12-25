// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateAssetResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *UpdateAssetResponseBody
	GetCode() *string
	SetData(v *UpdateAssetResponseBodyData) *UpdateAssetResponseBody
	GetData() *UpdateAssetResponseBodyData
	SetHttpStatusCode(v int32) *UpdateAssetResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *UpdateAssetResponseBody
	GetMessage() *string
	SetRequestId(v string) *UpdateAssetResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *UpdateAssetResponseBody
	GetSuccess() *bool
}

type UpdateAssetResponseBody struct {
	// The stable result code.
	//
	// example:
	//
	// SUCCESS
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The management attributes, chunking configuration snapshot, and processing status. Metadata is returned based on the effective view. Patches that affect retrieval return the previous effective values until asynchronous publishing is complete. Acceptance does not indicate that the new result is published. Poll the status in GetAsset until it reaches COMPLETED or FAILED. For the cause of failure, refer to lastError.
	Data *UpdateAssetResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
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
	// The request ID.
	//
	// example:
	//
	// 01A00000-0000-0000-0000-000000000001
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// Indicates whether the request is successful.
	Success *bool `json:"success,omitempty" xml:"success,omitempty"`
}

func (s UpdateAssetResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateAssetResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateAssetResponseBody) GetCode() *string {
	return s.Code
}

func (s *UpdateAssetResponseBody) GetData() *UpdateAssetResponseBodyData {
	return s.Data
}

func (s *UpdateAssetResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *UpdateAssetResponseBody) GetMessage() *string {
	return s.Message
}

func (s *UpdateAssetResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpdateAssetResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *UpdateAssetResponseBody) SetCode(v string) *UpdateAssetResponseBody {
	s.Code = &v
	return s
}

func (s *UpdateAssetResponseBody) SetData(v *UpdateAssetResponseBodyData) *UpdateAssetResponseBody {
	s.Data = v
	return s
}

func (s *UpdateAssetResponseBody) SetHttpStatusCode(v int32) *UpdateAssetResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *UpdateAssetResponseBody) SetMessage(v string) *UpdateAssetResponseBody {
	s.Message = &v
	return s
}

func (s *UpdateAssetResponseBody) SetRequestId(v string) *UpdateAssetResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpdateAssetResponseBody) SetSuccess(v bool) *UpdateAssetResponseBody {
	s.Success = &v
	return s
}

func (s *UpdateAssetResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateAssetResponseBodyData struct {
	// The stable ID of the asset. You can specify this ID when creating an asset. If assetId is not specified but clientToken is provided, the platform stably derives the ID based on the resource scope and clientToken. If neither is provided, a new asset is created for each request. Setting overwrite=true allows you to register a new upload session for the same asset, and the previously published version continues to be used until the new result is published.
	//
	// example:
	//
	// asset-001
	AssetId *string `json:"assetId,omitempty" xml:"assetId,omitempty"`
	// The number of currently published audio chunks.
	//
	// example:
	//
	// 0
	AudioChunkCount *int32 `json:"audioChunkCount,omitempty" xml:"audioChunkCount,omitempty"`
	// The effective chunking configuration used for the current asset processing. Explicitly uploaded configurations take precedence over the knowledge base default values. Subsequent modifications to the knowledge base configuration do not change this snapshot.
	ChunkConfiguration *UpdateAssetResponseBodyDataChunkConfiguration `json:"chunkConfiguration,omitempty" xml:"chunkConfiguration,omitempty" type:"Struct"`
	// The total number of chunks in the currently published result. This value is 0 before the first publishing. During re-chunking or editing, the count still reflects the published result.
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
	// The time in ISO 8601 UTC format.
	//
	// example:
	//
	// 2026-10-27T02:00:00Z
	CreatedAt *string `json:"createdAt,omitempty" xml:"createdAt,omitempty"`
	// The total duration of the audio or video in milliseconds.
	//
	// example:
	//
	// 3600000
	DurationMs *int64 `json:"durationMs,omitempty" xml:"durationMs,omitempty"`
	// Indicates whether the asset is enabled. If disabled, the asset is excluded from normal viewing, retrieval, and downloading. Management APIs remain subject to management permissions.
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
	// The number of chunks for standalone images and document-embedded images in the currently published result. This value is 0 when no images are published.
	//
	// example:
	//
	// 2
	ImageChunkCount *int32 `json:"imageChunkCount,omitempty" xml:"imageChunkCount,omitempty"`
	// The knowledge base to which the asset belongs.
	//
	// example:
	//
	// kb-001
	KnowledgeBaseId *string `json:"knowledgeBaseId,omitempty" xml:"knowledgeBaseId,omitempty"`
	// The data masking error for the current upload or processing. This does not include internal credentials, paths, and run IDs.
	LastError *UpdateAssetResponseBodyDataLastError `json:"lastError,omitempty" xml:"lastError,omitempty" type:"Struct"`
	// The complete list of effective metadata key-value pairs, including constants and system variable results. Patches involving retrieval projections do not overwrite previous effective values until new results are published.
	//
	// example:
	//
	// [{"key":"department","value":"engineering"}]
	Metadata []*UpdateAssetResponseBodyDataMetadata `json:"metadata,omitempty" xml:"metadata,omitempty" type:"Repeated"`
	// The display name of the asset. By default, the uploaded file name is used. You can modify the display name by calling UpdateAsset.
	//
	// example:
	//
	// guide.pdf
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// Indicates whether the published result is available. This value is true if a published version exists and the asset is neither disabled nor deleted. This value may still be true if re-chunking or editing fails, and is false if the first processing fails.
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
	// The import channel of the asset, such as UPLOAD or OSS. This is recorded by the platform based on the trusted access path and is not used to grant access permissions.
	//
	// example:
	//
	// UPLOAD
	SourceType *string `json:"sourceType,omitempty" xml:"sourceType,omitempty"`
	// The URI of the original source. This is used only for tracing, does not authorize downloads, and does not trigger server-side fetching.
	//
	// example:
	//
	// oss://source-bucket/path/guide.pdf
	SourceUri *string `json:"sourceUri,omitempty" xml:"sourceUri,omitempty"`
	// The current upload or processing status of the document. Poll GetAsset for upload, rebuild, and chunk text editing operations. PENDING indicates waiting for processing, PROCESSING indicates processing in progress, COMPLETED indicates that publishing is complete, and FAILED indicates a final failure with the cause returned in lastError. This does not represent the result of a specific historical request. No readable result is available if the first processing fails. During overwrite upload, rebuild, or editing, and after a failure, the published result remains readable if the enabled and deletion statuses allow it.
	//
	// example:
	//
	// PROCESSING
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The currently published tags of the asset. This is an empty array if no tags are added.
	//
	// example:
	//
	// ["设备维护"]
	Tags []*string `json:"tags,omitempty" xml:"tags,omitempty" type:"Repeated"`
	// The time in ISO 8601 UTC format.
	//
	// example:
	//
	// 2026-10-27T02:05:00Z
	UpdatedAt *string `json:"updatedAt,omitempty" xml:"updatedAt,omitempty"`
	// The number of published video chunks. Representative frames are not counted separately.
	//
	// example:
	//
	// 120
	VideoChunkCount *int32 `json:"videoChunkCount,omitempty" xml:"videoChunkCount,omitempty"`
	// The workspace to which the asset belongs.
	//
	// example:
	//
	// ws-001
	WorkspaceId *string `json:"workspaceId,omitempty" xml:"workspaceId,omitempty"`
}

func (s UpdateAssetResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s UpdateAssetResponseBodyData) GoString() string {
	return s.String()
}

func (s *UpdateAssetResponseBodyData) GetAssetId() *string {
	return s.AssetId
}

func (s *UpdateAssetResponseBodyData) GetAudioChunkCount() *int32 {
	return s.AudioChunkCount
}

func (s *UpdateAssetResponseBodyData) GetChunkConfiguration() *UpdateAssetResponseBodyDataChunkConfiguration {
	return s.ChunkConfiguration
}

func (s *UpdateAssetResponseBodyData) GetChunkCount() *int32 {
	return s.ChunkCount
}

func (s *UpdateAssetResponseBodyData) GetContentType() *string {
	return s.ContentType
}

func (s *UpdateAssetResponseBodyData) GetCreatedAt() *string {
	return s.CreatedAt
}

func (s *UpdateAssetResponseBodyData) GetDurationMs() *int64 {
	return s.DurationMs
}

func (s *UpdateAssetResponseBodyData) GetEnabled() *bool {
	return s.Enabled
}

func (s *UpdateAssetResponseBodyData) GetFileName() *string {
	return s.FileName
}

func (s *UpdateAssetResponseBodyData) GetImageChunkCount() *int32 {
	return s.ImageChunkCount
}

func (s *UpdateAssetResponseBodyData) GetKnowledgeBaseId() *string {
	return s.KnowledgeBaseId
}

func (s *UpdateAssetResponseBodyData) GetLastError() *UpdateAssetResponseBodyDataLastError {
	return s.LastError
}

func (s *UpdateAssetResponseBodyData) GetMetadata() []*UpdateAssetResponseBodyDataMetadata {
	return s.Metadata
}

func (s *UpdateAssetResponseBodyData) GetName() *string {
	return s.Name
}

func (s *UpdateAssetResponseBodyData) GetPublishedResultAvailable() *bool {
	return s.PublishedResultAvailable
}

func (s *UpdateAssetResponseBodyData) GetSizeBytes() *int64 {
	return s.SizeBytes
}

func (s *UpdateAssetResponseBodyData) GetSourceModifiedTime() *int64 {
	return s.SourceModifiedTime
}

func (s *UpdateAssetResponseBodyData) GetSourceType() *string {
	return s.SourceType
}

func (s *UpdateAssetResponseBodyData) GetSourceUri() *string {
	return s.SourceUri
}

func (s *UpdateAssetResponseBodyData) GetStatus() *string {
	return s.Status
}

func (s *UpdateAssetResponseBodyData) GetTags() []*string {
	return s.Tags
}

func (s *UpdateAssetResponseBodyData) GetUpdatedAt() *string {
	return s.UpdatedAt
}

func (s *UpdateAssetResponseBodyData) GetVideoChunkCount() *int32 {
	return s.VideoChunkCount
}

func (s *UpdateAssetResponseBodyData) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *UpdateAssetResponseBodyData) SetAssetId(v string) *UpdateAssetResponseBodyData {
	s.AssetId = &v
	return s
}

func (s *UpdateAssetResponseBodyData) SetAudioChunkCount(v int32) *UpdateAssetResponseBodyData {
	s.AudioChunkCount = &v
	return s
}

func (s *UpdateAssetResponseBodyData) SetChunkConfiguration(v *UpdateAssetResponseBodyDataChunkConfiguration) *UpdateAssetResponseBodyData {
	s.ChunkConfiguration = v
	return s
}

func (s *UpdateAssetResponseBodyData) SetChunkCount(v int32) *UpdateAssetResponseBodyData {
	s.ChunkCount = &v
	return s
}

func (s *UpdateAssetResponseBodyData) SetContentType(v string) *UpdateAssetResponseBodyData {
	s.ContentType = &v
	return s
}

func (s *UpdateAssetResponseBodyData) SetCreatedAt(v string) *UpdateAssetResponseBodyData {
	s.CreatedAt = &v
	return s
}

func (s *UpdateAssetResponseBodyData) SetDurationMs(v int64) *UpdateAssetResponseBodyData {
	s.DurationMs = &v
	return s
}

func (s *UpdateAssetResponseBodyData) SetEnabled(v bool) *UpdateAssetResponseBodyData {
	s.Enabled = &v
	return s
}

func (s *UpdateAssetResponseBodyData) SetFileName(v string) *UpdateAssetResponseBodyData {
	s.FileName = &v
	return s
}

func (s *UpdateAssetResponseBodyData) SetImageChunkCount(v int32) *UpdateAssetResponseBodyData {
	s.ImageChunkCount = &v
	return s
}

func (s *UpdateAssetResponseBodyData) SetKnowledgeBaseId(v string) *UpdateAssetResponseBodyData {
	s.KnowledgeBaseId = &v
	return s
}

func (s *UpdateAssetResponseBodyData) SetLastError(v *UpdateAssetResponseBodyDataLastError) *UpdateAssetResponseBodyData {
	s.LastError = v
	return s
}

func (s *UpdateAssetResponseBodyData) SetMetadata(v []*UpdateAssetResponseBodyDataMetadata) *UpdateAssetResponseBodyData {
	s.Metadata = v
	return s
}

func (s *UpdateAssetResponseBodyData) SetName(v string) *UpdateAssetResponseBodyData {
	s.Name = &v
	return s
}

func (s *UpdateAssetResponseBodyData) SetPublishedResultAvailable(v bool) *UpdateAssetResponseBodyData {
	s.PublishedResultAvailable = &v
	return s
}

func (s *UpdateAssetResponseBodyData) SetSizeBytes(v int64) *UpdateAssetResponseBodyData {
	s.SizeBytes = &v
	return s
}

func (s *UpdateAssetResponseBodyData) SetSourceModifiedTime(v int64) *UpdateAssetResponseBodyData {
	s.SourceModifiedTime = &v
	return s
}

func (s *UpdateAssetResponseBodyData) SetSourceType(v string) *UpdateAssetResponseBodyData {
	s.SourceType = &v
	return s
}

func (s *UpdateAssetResponseBodyData) SetSourceUri(v string) *UpdateAssetResponseBodyData {
	s.SourceUri = &v
	return s
}

func (s *UpdateAssetResponseBodyData) SetStatus(v string) *UpdateAssetResponseBodyData {
	s.Status = &v
	return s
}

func (s *UpdateAssetResponseBodyData) SetTags(v []*string) *UpdateAssetResponseBodyData {
	s.Tags = v
	return s
}

func (s *UpdateAssetResponseBodyData) SetUpdatedAt(v string) *UpdateAssetResponseBodyData {
	s.UpdatedAt = &v
	return s
}

func (s *UpdateAssetResponseBodyData) SetVideoChunkCount(v int32) *UpdateAssetResponseBodyData {
	s.VideoChunkCount = &v
	return s
}

func (s *UpdateAssetResponseBodyData) SetWorkspaceId(v string) *UpdateAssetResponseBodyData {
	s.WorkspaceId = &v
	return s
}

func (s *UpdateAssetResponseBodyData) Validate() error {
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

type UpdateAssetResponseBodyDataChunkConfiguration struct {
	// Required for the BY_HEADING strategy. The value ranges from 1 to 6. Headings at or above this level are used as boundaries. Deeper headings are retained in the text. Overlong sections fall back to paragraph or sentence chunking. Documents without headings fall back to intelligent chunking. This field is ignored for other strategies and is validated by the backend according to the strategy.
	//
	// example:
	//
	// 2
	HeadingLevel *int32 `json:"headingLevel,omitempty" xml:"headingLevel,omitempty"`
	// The maximum chunk size ranges from 1 to 6000 characters. This follows the character length metric of EB and is not the number of tokens. If omitted, the server default value is used.
	//
	// example:
	//
	// 512
	MaxChunkSize *int32 `json:"maxChunkSize,omitempty" xml:"maxChunkSize,omitempty"`
	// Valid only for the BY_LENGTH strategy. The unit is characters, and the default value is 0. The valid value must be greater than or equal to 0 and less than the valid maxChunkSize. The total length after overlapping must not exceed the maximum chunk size. This field is ignored for other strategies and is validated by the backend according to the strategy.
	//
	// example:
	//
	// 40
	OverlapSize *int32 `json:"overlapSize,omitempty" xml:"overlapSize,omitempty"`
	// The text preprocessing rules applied before chunking.
	PreprocessRules *UpdateAssetResponseBodyDataChunkConfigurationPreprocessRules `json:"preprocessRules,omitempty" xml:"preprocessRules,omitempty" type:"Struct"`
	// Required and non-empty when the strategy is BY_SEPARATOR. The separator is matched as a whole literal string without using regular expressions. This field is ignored for other strategies.
	//
	// example:
	//
	// \n\n
	Separator *string `json:"separator,omitempty" xml:"separator,omitempty"`
	// The saved chunking strategy. AUTO indicates automatic chunking, and BY_SEPARATOR indicates chunking by separator. BY_LENGTH and BY_HEADING are returned only for compatibility with historical configurations. When creating or updating a configuration in the first phase, only AUTO and BY_SEPARATOR are accepted.
	//
	// This parameter is required.
	//
	// example:
	//
	// AUTO
	Strategy *string `json:"strategy,omitempty" xml:"strategy,omitempty"`
}

func (s UpdateAssetResponseBodyDataChunkConfiguration) String() string {
	return dara.Prettify(s)
}

func (s UpdateAssetResponseBodyDataChunkConfiguration) GoString() string {
	return s.String()
}

func (s *UpdateAssetResponseBodyDataChunkConfiguration) GetHeadingLevel() *int32 {
	return s.HeadingLevel
}

func (s *UpdateAssetResponseBodyDataChunkConfiguration) GetMaxChunkSize() *int32 {
	return s.MaxChunkSize
}

func (s *UpdateAssetResponseBodyDataChunkConfiguration) GetOverlapSize() *int32 {
	return s.OverlapSize
}

func (s *UpdateAssetResponseBodyDataChunkConfiguration) GetPreprocessRules() *UpdateAssetResponseBodyDataChunkConfigurationPreprocessRules {
	return s.PreprocessRules
}

func (s *UpdateAssetResponseBodyDataChunkConfiguration) GetSeparator() *string {
	return s.Separator
}

func (s *UpdateAssetResponseBodyDataChunkConfiguration) GetStrategy() *string {
	return s.Strategy
}

func (s *UpdateAssetResponseBodyDataChunkConfiguration) SetHeadingLevel(v int32) *UpdateAssetResponseBodyDataChunkConfiguration {
	s.HeadingLevel = &v
	return s
}

func (s *UpdateAssetResponseBodyDataChunkConfiguration) SetMaxChunkSize(v int32) *UpdateAssetResponseBodyDataChunkConfiguration {
	s.MaxChunkSize = &v
	return s
}

func (s *UpdateAssetResponseBodyDataChunkConfiguration) SetOverlapSize(v int32) *UpdateAssetResponseBodyDataChunkConfiguration {
	s.OverlapSize = &v
	return s
}

func (s *UpdateAssetResponseBodyDataChunkConfiguration) SetPreprocessRules(v *UpdateAssetResponseBodyDataChunkConfigurationPreprocessRules) *UpdateAssetResponseBodyDataChunkConfiguration {
	s.PreprocessRules = v
	return s
}

func (s *UpdateAssetResponseBodyDataChunkConfiguration) SetSeparator(v string) *UpdateAssetResponseBodyDataChunkConfiguration {
	s.Separator = &v
	return s
}

func (s *UpdateAssetResponseBodyDataChunkConfiguration) SetStrategy(v string) *UpdateAssetResponseBodyDataChunkConfiguration {
	s.Strategy = &v
	return s
}

func (s *UpdateAssetResponseBodyDataChunkConfiguration) Validate() error {
	if s.PreprocessRules != nil {
		if err := s.PreprocessRules.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateAssetResponseBodyDataChunkConfigurationPreprocessRules struct {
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

func (s UpdateAssetResponseBodyDataChunkConfigurationPreprocessRules) String() string {
	return dara.Prettify(s)
}

func (s UpdateAssetResponseBodyDataChunkConfigurationPreprocessRules) GoString() string {
	return s.String()
}

func (s *UpdateAssetResponseBodyDataChunkConfigurationPreprocessRules) GetRemoveUrlsAndEmails() *bool {
	return s.RemoveUrlsAndEmails
}

func (s *UpdateAssetResponseBodyDataChunkConfigurationPreprocessRules) GetReplaceConsecutiveWhitespace() *bool {
	return s.ReplaceConsecutiveWhitespace
}

func (s *UpdateAssetResponseBodyDataChunkConfigurationPreprocessRules) SetRemoveUrlsAndEmails(v bool) *UpdateAssetResponseBodyDataChunkConfigurationPreprocessRules {
	s.RemoveUrlsAndEmails = &v
	return s
}

func (s *UpdateAssetResponseBodyDataChunkConfigurationPreprocessRules) SetReplaceConsecutiveWhitespace(v bool) *UpdateAssetResponseBodyDataChunkConfigurationPreprocessRules {
	s.ReplaceConsecutiveWhitespace = &v
	return s
}

func (s *UpdateAssetResponseBodyDataChunkConfigurationPreprocessRules) Validate() error {
	return dara.Validate(s)
}

type UpdateAssetResponseBodyDataLastError struct {
	// The stable product error code. It does not return internal task identifiers, call stacks, or storage addresses.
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

func (s UpdateAssetResponseBodyDataLastError) String() string {
	return dara.Prettify(s)
}

func (s UpdateAssetResponseBodyDataLastError) GoString() string {
	return s.String()
}

func (s *UpdateAssetResponseBodyDataLastError) GetCode() *string {
	return s.Code
}

func (s *UpdateAssetResponseBodyDataLastError) GetMessage() *string {
	return s.Message
}

func (s *UpdateAssetResponseBodyDataLastError) SetCode(v string) *UpdateAssetResponseBodyDataLastError {
	s.Code = &v
	return s
}

func (s *UpdateAssetResponseBodyDataLastError) SetMessage(v string) *UpdateAssetResponseBodyDataLastError {
	s.Message = &v
	return s
}

func (s *UpdateAssetResponseBodyDataLastError) Validate() error {
	return dara.Validate(s)
}

type UpdateAssetResponseBodyDataMetadata struct {
	// The name of the field declared in metadataSchema. The field name must be unique within the same request. Fixed value and system variable fields are generated by the server and cannot be overwritten by customers.
	//
	// This parameter is required.
	//
	// example:
	//
	// department
	Key *string `json:"key,omitempty" xml:"key,omitempty"`
	// The string parsed according to the schema type. If omitted or empty during upload, it indicates that no value is assigned and the field is populated by the schema. In UpdateAsset, if the value is omitted, null, or an empty string, the key is deleted. Unsubmitted keys remain unchanged. For DATETIME, ISO 8601 format with time zone, yyyy-MM-dd HH:mm:ss, or yyyy-MM-dd is accepted.
	//
	// example:
	//
	// engineering
	Value *string `json:"value,omitempty" xml:"value,omitempty"`
}

func (s UpdateAssetResponseBodyDataMetadata) String() string {
	return dara.Prettify(s)
}

func (s UpdateAssetResponseBodyDataMetadata) GoString() string {
	return s.String()
}

func (s *UpdateAssetResponseBodyDataMetadata) GetKey() *string {
	return s.Key
}

func (s *UpdateAssetResponseBodyDataMetadata) GetValue() *string {
	return s.Value
}

func (s *UpdateAssetResponseBodyDataMetadata) SetKey(v string) *UpdateAssetResponseBodyDataMetadata {
	s.Key = &v
	return s
}

func (s *UpdateAssetResponseBodyDataMetadata) SetValue(v string) *UpdateAssetResponseBodyDataMetadata {
	s.Value = &v
	return s
}

func (s *UpdateAssetResponseBodyDataMetadata) Validate() error {
	return dara.Validate(s)
}

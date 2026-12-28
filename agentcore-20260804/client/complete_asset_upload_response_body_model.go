// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCompleteAssetUploadResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *CompleteAssetUploadResponseBody
	GetCode() *string
	SetData(v *CompleteAssetUploadResponseBodyData) *CompleteAssetUploadResponseBody
	GetData() *CompleteAssetUploadResponseBodyData
	SetHttpStatusCode(v int32) *CompleteAssetUploadResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *CompleteAssetUploadResponseBody
	GetMessage() *string
	SetRequestId(v string) *CompleteAssetUploadResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *CompleteAssetUploadResponseBody
	GetSuccess() *bool
}

type CompleteAssetUploadResponseBody struct {
	// The stable result code.
	//
	// example:
	//
	// SUCCESS
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The asset management properties, actual file size, source, metadata, chunking configuration, and processing status after the upload is confirmed. Acceptance does not mean that new results are published. Poll the status of GetAsset until it reaches COMPLETED or FAILED. For the cause of failure, see lastError.
	Data *CompleteAssetUploadResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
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

func (s CompleteAssetUploadResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CompleteAssetUploadResponseBody) GoString() string {
	return s.String()
}

func (s *CompleteAssetUploadResponseBody) GetCode() *string {
	return s.Code
}

func (s *CompleteAssetUploadResponseBody) GetData() *CompleteAssetUploadResponseBodyData {
	return s.Data
}

func (s *CompleteAssetUploadResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *CompleteAssetUploadResponseBody) GetMessage() *string {
	return s.Message
}

func (s *CompleteAssetUploadResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CompleteAssetUploadResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *CompleteAssetUploadResponseBody) SetCode(v string) *CompleteAssetUploadResponseBody {
	s.Code = &v
	return s
}

func (s *CompleteAssetUploadResponseBody) SetData(v *CompleteAssetUploadResponseBodyData) *CompleteAssetUploadResponseBody {
	s.Data = v
	return s
}

func (s *CompleteAssetUploadResponseBody) SetHttpStatusCode(v int32) *CompleteAssetUploadResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *CompleteAssetUploadResponseBody) SetMessage(v string) *CompleteAssetUploadResponseBody {
	s.Message = &v
	return s
}

func (s *CompleteAssetUploadResponseBody) SetRequestId(v string) *CompleteAssetUploadResponseBody {
	s.RequestId = &v
	return s
}

func (s *CompleteAssetUploadResponseBody) SetSuccess(v bool) *CompleteAssetUploadResponseBody {
	s.Success = &v
	return s
}

func (s *CompleteAssetUploadResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CompleteAssetUploadResponseBodyData struct {
	// The stable ID of the asset. You can specify this ID when creating an asset. If assetId is not specified but clientToken is provided, the platform stably derives the ID based on the resource scope and clientToken. If neither is provided, a new asset is created for each request. If overwrite=true, a new upload session can be registered for the same asset, and the old published version continues to be used before new results are published.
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
	// The effective chunking configuration used for this asset processing. Explicitly uploaded configurations take precedence over knowledge base defaults. Subsequent modifications to the knowledge base configuration do not change this snapshot.
	ChunkConfiguration *CompleteAssetUploadResponseBodyDataChunkConfiguration `json:"chunkConfiguration,omitempty" xml:"chunkConfiguration,omitempty" type:"Struct"`
	// The total number of chunks in the currently published results. This value is 0 before the first publication. During re-chunking or editing, the published results are still counted.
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
	// The total duration of the audio or video in milliseconds.
	//
	// example:
	//
	// 3600000
	DurationMs *int64 `json:"durationMs,omitempty" xml:"durationMs,omitempty"`
	// Specifies whether the asset is enabled. If disabled, the asset is excluded from regular viewing, retrieval, and downloading. Management APIs remain subject to management permissions.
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
	// The number of chunks for standalone images and embedded images in documents within the currently published results. This value is 0 when no images are published.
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
	LastError *CompleteAssetUploadResponseBodyDataLastError `json:"lastError,omitempty" xml:"lastError,omitempty" type:"Struct"`
	// The complete list of effective metadata key-value pairs, including constants and system variable results. Patches that involve retrieval projections do not overwrite previous effective values until new results are published.
	//
	// example:
	//
	// [{"key":"department","value":"engineering"}]
	Metadata []*CompleteAssetUploadResponseBodyDataMetadata `json:"metadata,omitempty" xml:"metadata,omitempty" type:"Repeated"`
	// The default value is the uploaded file name. You can modify the display name by calling UpdateAsset.
	//
	// example:
	//
	// guide.pdf
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// Indicates whether a published version exists and the asset is neither disabled nor deleted. This value may still be true if re-chunking or editing fails, but it is false if the initial processing fails.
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
	// The asset import channel, such as UPLOAD or OSS. This is recorded by the platform based on the trusted access path and is not used to grant access permissions.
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
	// The current upload or processing status of the document. Upload, rebuild, and chunk body editing operations are polled through GetAsset. PENDING indicates waiting for processing. PROCESSING indicates that processing is in progress. COMPLETED indicates that publication is finished. FAILED indicates final failure, and lastError is returned. This does not represent the result of a specific historical request. No readable results are available if the initial processing fails. During overwrite upload, rebuild, or editing, and after a failure, published results remain readable if the enabled and deletion statuses allow.
	//
	// example:
	//
	// PROCESSING
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The currently published asset tags. This is an empty array if no tags are applied.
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

func (s CompleteAssetUploadResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s CompleteAssetUploadResponseBodyData) GoString() string {
	return s.String()
}

func (s *CompleteAssetUploadResponseBodyData) GetAssetId() *string {
	return s.AssetId
}

func (s *CompleteAssetUploadResponseBodyData) GetAudioChunkCount() *int32 {
	return s.AudioChunkCount
}

func (s *CompleteAssetUploadResponseBodyData) GetChunkConfiguration() *CompleteAssetUploadResponseBodyDataChunkConfiguration {
	return s.ChunkConfiguration
}

func (s *CompleteAssetUploadResponseBodyData) GetChunkCount() *int32 {
	return s.ChunkCount
}

func (s *CompleteAssetUploadResponseBodyData) GetContentType() *string {
	return s.ContentType
}

func (s *CompleteAssetUploadResponseBodyData) GetCreatedAt() *string {
	return s.CreatedAt
}

func (s *CompleteAssetUploadResponseBodyData) GetDurationMs() *int64 {
	return s.DurationMs
}

func (s *CompleteAssetUploadResponseBodyData) GetEnabled() *bool {
	return s.Enabled
}

func (s *CompleteAssetUploadResponseBodyData) GetFileName() *string {
	return s.FileName
}

func (s *CompleteAssetUploadResponseBodyData) GetImageChunkCount() *int32 {
	return s.ImageChunkCount
}

func (s *CompleteAssetUploadResponseBodyData) GetKnowledgeBaseId() *string {
	return s.KnowledgeBaseId
}

func (s *CompleteAssetUploadResponseBodyData) GetLastError() *CompleteAssetUploadResponseBodyDataLastError {
	return s.LastError
}

func (s *CompleteAssetUploadResponseBodyData) GetMetadata() []*CompleteAssetUploadResponseBodyDataMetadata {
	return s.Metadata
}

func (s *CompleteAssetUploadResponseBodyData) GetName() *string {
	return s.Name
}

func (s *CompleteAssetUploadResponseBodyData) GetPublishedResultAvailable() *bool {
	return s.PublishedResultAvailable
}

func (s *CompleteAssetUploadResponseBodyData) GetSizeBytes() *int64 {
	return s.SizeBytes
}

func (s *CompleteAssetUploadResponseBodyData) GetSourceModifiedTime() *int64 {
	return s.SourceModifiedTime
}

func (s *CompleteAssetUploadResponseBodyData) GetSourceType() *string {
	return s.SourceType
}

func (s *CompleteAssetUploadResponseBodyData) GetSourceUri() *string {
	return s.SourceUri
}

func (s *CompleteAssetUploadResponseBodyData) GetStatus() *string {
	return s.Status
}

func (s *CompleteAssetUploadResponseBodyData) GetTags() []*string {
	return s.Tags
}

func (s *CompleteAssetUploadResponseBodyData) GetUpdatedAt() *string {
	return s.UpdatedAt
}

func (s *CompleteAssetUploadResponseBodyData) GetVideoChunkCount() *int32 {
	return s.VideoChunkCount
}

func (s *CompleteAssetUploadResponseBodyData) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *CompleteAssetUploadResponseBodyData) SetAssetId(v string) *CompleteAssetUploadResponseBodyData {
	s.AssetId = &v
	return s
}

func (s *CompleteAssetUploadResponseBodyData) SetAudioChunkCount(v int32) *CompleteAssetUploadResponseBodyData {
	s.AudioChunkCount = &v
	return s
}

func (s *CompleteAssetUploadResponseBodyData) SetChunkConfiguration(v *CompleteAssetUploadResponseBodyDataChunkConfiguration) *CompleteAssetUploadResponseBodyData {
	s.ChunkConfiguration = v
	return s
}

func (s *CompleteAssetUploadResponseBodyData) SetChunkCount(v int32) *CompleteAssetUploadResponseBodyData {
	s.ChunkCount = &v
	return s
}

func (s *CompleteAssetUploadResponseBodyData) SetContentType(v string) *CompleteAssetUploadResponseBodyData {
	s.ContentType = &v
	return s
}

func (s *CompleteAssetUploadResponseBodyData) SetCreatedAt(v string) *CompleteAssetUploadResponseBodyData {
	s.CreatedAt = &v
	return s
}

func (s *CompleteAssetUploadResponseBodyData) SetDurationMs(v int64) *CompleteAssetUploadResponseBodyData {
	s.DurationMs = &v
	return s
}

func (s *CompleteAssetUploadResponseBodyData) SetEnabled(v bool) *CompleteAssetUploadResponseBodyData {
	s.Enabled = &v
	return s
}

func (s *CompleteAssetUploadResponseBodyData) SetFileName(v string) *CompleteAssetUploadResponseBodyData {
	s.FileName = &v
	return s
}

func (s *CompleteAssetUploadResponseBodyData) SetImageChunkCount(v int32) *CompleteAssetUploadResponseBodyData {
	s.ImageChunkCount = &v
	return s
}

func (s *CompleteAssetUploadResponseBodyData) SetKnowledgeBaseId(v string) *CompleteAssetUploadResponseBodyData {
	s.KnowledgeBaseId = &v
	return s
}

func (s *CompleteAssetUploadResponseBodyData) SetLastError(v *CompleteAssetUploadResponseBodyDataLastError) *CompleteAssetUploadResponseBodyData {
	s.LastError = v
	return s
}

func (s *CompleteAssetUploadResponseBodyData) SetMetadata(v []*CompleteAssetUploadResponseBodyDataMetadata) *CompleteAssetUploadResponseBodyData {
	s.Metadata = v
	return s
}

func (s *CompleteAssetUploadResponseBodyData) SetName(v string) *CompleteAssetUploadResponseBodyData {
	s.Name = &v
	return s
}

func (s *CompleteAssetUploadResponseBodyData) SetPublishedResultAvailable(v bool) *CompleteAssetUploadResponseBodyData {
	s.PublishedResultAvailable = &v
	return s
}

func (s *CompleteAssetUploadResponseBodyData) SetSizeBytes(v int64) *CompleteAssetUploadResponseBodyData {
	s.SizeBytes = &v
	return s
}

func (s *CompleteAssetUploadResponseBodyData) SetSourceModifiedTime(v int64) *CompleteAssetUploadResponseBodyData {
	s.SourceModifiedTime = &v
	return s
}

func (s *CompleteAssetUploadResponseBodyData) SetSourceType(v string) *CompleteAssetUploadResponseBodyData {
	s.SourceType = &v
	return s
}

func (s *CompleteAssetUploadResponseBodyData) SetSourceUri(v string) *CompleteAssetUploadResponseBodyData {
	s.SourceUri = &v
	return s
}

func (s *CompleteAssetUploadResponseBodyData) SetStatus(v string) *CompleteAssetUploadResponseBodyData {
	s.Status = &v
	return s
}

func (s *CompleteAssetUploadResponseBodyData) SetTags(v []*string) *CompleteAssetUploadResponseBodyData {
	s.Tags = v
	return s
}

func (s *CompleteAssetUploadResponseBodyData) SetUpdatedAt(v string) *CompleteAssetUploadResponseBodyData {
	s.UpdatedAt = &v
	return s
}

func (s *CompleteAssetUploadResponseBodyData) SetVideoChunkCount(v int32) *CompleteAssetUploadResponseBodyData {
	s.VideoChunkCount = &v
	return s
}

func (s *CompleteAssetUploadResponseBodyData) SetWorkspaceId(v string) *CompleteAssetUploadResponseBodyData {
	s.WorkspaceId = &v
	return s
}

func (s *CompleteAssetUploadResponseBodyData) Validate() error {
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

type CompleteAssetUploadResponseBodyDataChunkConfiguration struct {
	// Required when the strategy is BY_HEADING. The value ranges from 1 to 6. Headings at or above this level are used as boundaries. Deeper headings are kept in the body text. Overlong sections fall back to paragraph or sentence splitting. Documents without headings fall back to intelligent splitting. This parameter is ignored for other strategies and is validated by the backend based on the strategy.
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
	// Effective only when the strategy is BY_LENGTH. The unit is characters, and the default value is 0. The valid value must be greater than or equal to 0 and less than the effective maxChunkSize. The length after overlapping must not exceed the maximum chunk length. This parameter is ignored for other strategies and is validated by the backend based on the strategy.
	//
	// example:
	//
	// 40
	OverlapSize *int32 `json:"overlapSize,omitempty" xml:"overlapSize,omitempty"`
	// The text preprocessing rules applied before splitting.
	PreprocessRules *CompleteAssetUploadResponseBodyDataChunkConfigurationPreprocessRules `json:"preprocessRules,omitempty" xml:"preprocessRules,omitempty" type:"Struct"`
	// Required and non-empty when the strategy is BY_SEPARATOR. The separator is matched as a whole literal string without using regular expressions. This parameter is ignored for other strategies.
	//
	// example:
	//
	// \n\n
	Separator *string `json:"separator,omitempty" xml:"separator,omitempty"`
	// The saved chunking strategy. AUTO indicates automatic chunking, and BY_SEPARATOR indicates chunking by separator. BY_LENGTH and BY_HEADING are returned only for backward compatibility with historical configurations. Only AUTO and BY_SEPARATOR are accepted when creating or updating configurations in the first phase.
	//
	// This parameter is required.
	//
	// example:
	//
	// AUTO
	Strategy *string `json:"strategy,omitempty" xml:"strategy,omitempty"`
}

func (s CompleteAssetUploadResponseBodyDataChunkConfiguration) String() string {
	return dara.Prettify(s)
}

func (s CompleteAssetUploadResponseBodyDataChunkConfiguration) GoString() string {
	return s.String()
}

func (s *CompleteAssetUploadResponseBodyDataChunkConfiguration) GetHeadingLevel() *int32 {
	return s.HeadingLevel
}

func (s *CompleteAssetUploadResponseBodyDataChunkConfiguration) GetMaxChunkSize() *int32 {
	return s.MaxChunkSize
}

func (s *CompleteAssetUploadResponseBodyDataChunkConfiguration) GetOverlapSize() *int32 {
	return s.OverlapSize
}

func (s *CompleteAssetUploadResponseBodyDataChunkConfiguration) GetPreprocessRules() *CompleteAssetUploadResponseBodyDataChunkConfigurationPreprocessRules {
	return s.PreprocessRules
}

func (s *CompleteAssetUploadResponseBodyDataChunkConfiguration) GetSeparator() *string {
	return s.Separator
}

func (s *CompleteAssetUploadResponseBodyDataChunkConfiguration) GetStrategy() *string {
	return s.Strategy
}

func (s *CompleteAssetUploadResponseBodyDataChunkConfiguration) SetHeadingLevel(v int32) *CompleteAssetUploadResponseBodyDataChunkConfiguration {
	s.HeadingLevel = &v
	return s
}

func (s *CompleteAssetUploadResponseBodyDataChunkConfiguration) SetMaxChunkSize(v int32) *CompleteAssetUploadResponseBodyDataChunkConfiguration {
	s.MaxChunkSize = &v
	return s
}

func (s *CompleteAssetUploadResponseBodyDataChunkConfiguration) SetOverlapSize(v int32) *CompleteAssetUploadResponseBodyDataChunkConfiguration {
	s.OverlapSize = &v
	return s
}

func (s *CompleteAssetUploadResponseBodyDataChunkConfiguration) SetPreprocessRules(v *CompleteAssetUploadResponseBodyDataChunkConfigurationPreprocessRules) *CompleteAssetUploadResponseBodyDataChunkConfiguration {
	s.PreprocessRules = v
	return s
}

func (s *CompleteAssetUploadResponseBodyDataChunkConfiguration) SetSeparator(v string) *CompleteAssetUploadResponseBodyDataChunkConfiguration {
	s.Separator = &v
	return s
}

func (s *CompleteAssetUploadResponseBodyDataChunkConfiguration) SetStrategy(v string) *CompleteAssetUploadResponseBodyDataChunkConfiguration {
	s.Strategy = &v
	return s
}

func (s *CompleteAssetUploadResponseBodyDataChunkConfiguration) Validate() error {
	if s.PreprocessRules != nil {
		if err := s.PreprocessRules.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CompleteAssetUploadResponseBodyDataChunkConfigurationPreprocessRules struct {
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

func (s CompleteAssetUploadResponseBodyDataChunkConfigurationPreprocessRules) String() string {
	return dara.Prettify(s)
}

func (s CompleteAssetUploadResponseBodyDataChunkConfigurationPreprocessRules) GoString() string {
	return s.String()
}

func (s *CompleteAssetUploadResponseBodyDataChunkConfigurationPreprocessRules) GetRemoveUrlsAndEmails() *bool {
	return s.RemoveUrlsAndEmails
}

func (s *CompleteAssetUploadResponseBodyDataChunkConfigurationPreprocessRules) GetReplaceConsecutiveWhitespace() *bool {
	return s.ReplaceConsecutiveWhitespace
}

func (s *CompleteAssetUploadResponseBodyDataChunkConfigurationPreprocessRules) SetRemoveUrlsAndEmails(v bool) *CompleteAssetUploadResponseBodyDataChunkConfigurationPreprocessRules {
	s.RemoveUrlsAndEmails = &v
	return s
}

func (s *CompleteAssetUploadResponseBodyDataChunkConfigurationPreprocessRules) SetReplaceConsecutiveWhitespace(v bool) *CompleteAssetUploadResponseBodyDataChunkConfigurationPreprocessRules {
	s.ReplaceConsecutiveWhitespace = &v
	return s
}

func (s *CompleteAssetUploadResponseBodyDataChunkConfigurationPreprocessRules) Validate() error {
	return dara.Validate(s)
}

type CompleteAssetUploadResponseBodyDataLastError struct {
	// The stable product error code. Internal task identifiers, stack traces, and storage addresses are not returned.
	//
	// example:
	//
	// ProcessingFailed
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The sanitized error summary that can be displayed to users.
	//
	// example:
	//
	// File parsing failed
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
}

func (s CompleteAssetUploadResponseBodyDataLastError) String() string {
	return dara.Prettify(s)
}

func (s CompleteAssetUploadResponseBodyDataLastError) GoString() string {
	return s.String()
}

func (s *CompleteAssetUploadResponseBodyDataLastError) GetCode() *string {
	return s.Code
}

func (s *CompleteAssetUploadResponseBodyDataLastError) GetMessage() *string {
	return s.Message
}

func (s *CompleteAssetUploadResponseBodyDataLastError) SetCode(v string) *CompleteAssetUploadResponseBodyDataLastError {
	s.Code = &v
	return s
}

func (s *CompleteAssetUploadResponseBodyDataLastError) SetMessage(v string) *CompleteAssetUploadResponseBodyDataLastError {
	s.Message = &v
	return s
}

func (s *CompleteAssetUploadResponseBodyDataLastError) Validate() error {
	return dara.Validate(s)
}

type CompleteAssetUploadResponseBodyDataMetadata struct {
	// The field name declared in metadataSchema. It must be unique within the same request. Fixed-value and system variable fields are generated by the server and cannot be overwritten by clients.
	//
	// This parameter is required.
	//
	// example:
	//
	// department
	Key *string `json:"key,omitempty" xml:"key,omitempty"`
	// The string parsed based on the schema type. Omitting the field or providing a null value during upload indicates that no value is assigned, and the field is populated by the schema. In UpdateAsset, omitting the field, specifying null, or providing an empty string deletes the key, while unsubmitted keys remain unchanged. The DATETIME type accepts ISO 8601 format with a time zone, yyyy-MM-dd HH:mm:ss, or yyyy-MM-dd.
	//
	// example:
	//
	// engineering
	Value *string `json:"value,omitempty" xml:"value,omitempty"`
}

func (s CompleteAssetUploadResponseBodyDataMetadata) String() string {
	return dara.Prettify(s)
}

func (s CompleteAssetUploadResponseBodyDataMetadata) GoString() string {
	return s.String()
}

func (s *CompleteAssetUploadResponseBodyDataMetadata) GetKey() *string {
	return s.Key
}

func (s *CompleteAssetUploadResponseBodyDataMetadata) GetValue() *string {
	return s.Value
}

func (s *CompleteAssetUploadResponseBodyDataMetadata) SetKey(v string) *CompleteAssetUploadResponseBodyDataMetadata {
	s.Key = &v
	return s
}

func (s *CompleteAssetUploadResponseBodyDataMetadata) SetValue(v string) *CompleteAssetUploadResponseBodyDataMetadata {
	s.Value = &v
	return s
}

func (s *CompleteAssetUploadResponseBodyDataMetadata) Validate() error {
	return dara.Validate(s)
}

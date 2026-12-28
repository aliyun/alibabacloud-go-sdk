// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAssetResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *GetAssetResponseBody
	GetCode() *string
	SetData(v *GetAssetResponseBodyData) *GetAssetResponseBody
	GetData() *GetAssetResponseBodyData
	SetHttpStatusCode(v int32) *GetAssetResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *GetAssetResponseBody
	GetMessage() *string
	SetRequestId(v string) *GetAssetResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *GetAssetResponseBody
	GetSuccess() *bool
}

type GetAssetResponseBody struct {
	// The stable result code.
	//
	// example:
	//
	// SUCCESS
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The asset management properties, original file name, source, number of chunks, metadata, asset-level chunking configuration snapshot, and the current status, lastError, and publishedResultAvailable. This does not include chunkUpdate or clientToken.
	Data *GetAssetResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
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

func (s GetAssetResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetAssetResponseBody) GoString() string {
	return s.String()
}

func (s *GetAssetResponseBody) GetCode() *string {
	return s.Code
}

func (s *GetAssetResponseBody) GetData() *GetAssetResponseBodyData {
	return s.Data
}

func (s *GetAssetResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *GetAssetResponseBody) GetMessage() *string {
	return s.Message
}

func (s *GetAssetResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetAssetResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *GetAssetResponseBody) SetCode(v string) *GetAssetResponseBody {
	s.Code = &v
	return s
}

func (s *GetAssetResponseBody) SetData(v *GetAssetResponseBodyData) *GetAssetResponseBody {
	s.Data = v
	return s
}

func (s *GetAssetResponseBody) SetHttpStatusCode(v int32) *GetAssetResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *GetAssetResponseBody) SetMessage(v string) *GetAssetResponseBody {
	s.Message = &v
	return s
}

func (s *GetAssetResponseBody) SetRequestId(v string) *GetAssetResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetAssetResponseBody) SetSuccess(v bool) *GetAssetResponseBody {
	s.Success = &v
	return s
}

func (s *GetAssetResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetAssetResponseBodyData struct {
	// The stable ID of the asset. You can specify this ID when creating an asset. If assetId is not specified but clientToken is provided, the platform stably derives the ID based on the resource scope and clientToken. If neither is provided, a new asset is created for each request. If overwrite is set to true, a new upload session can be registered for the same asset, and the previously published version continues to be used until the new result is published.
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
	ChunkConfiguration *GetAssetResponseBodyDataChunkConfiguration `json:"chunkConfiguration,omitempty" xml:"chunkConfiguration,omitempty" type:"Struct"`
	// The total number of chunks in the currently published result. This value is 0 before the first publication. During re-chunking or editing, it still counts the published result.
	//
	// example:
	//
	// 20
	ChunkCount *int32 `json:"chunkCount,omitempty" xml:"chunkCount,omitempty"`
	// The MIME type of the original file uploaded for the asset.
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
	// The number of chunks for standalone images and embedded images in documents within the currently published result. This value is 0 when no images are published.
	//
	// example:
	//
	// 2
	ImageChunkCount *int32 `json:"imageChunkCount,omitempty" xml:"imageChunkCount,omitempty"`
	// The ID of the knowledge base to which the asset belongs.
	//
	// example:
	//
	// kb-001
	KnowledgeBaseId *string `json:"knowledgeBaseId,omitempty" xml:"knowledgeBaseId,omitempty"`
	// The data masking error for the current upload or processing. This does not include internal credentials, paths, and run IDs.
	LastError *GetAssetResponseBodyDataLastError `json:"lastError,omitempty" xml:"lastError,omitempty" type:"Struct"`
	// The complete list of effective metadata key-value pairs, including constants and system variable results. Patches related to retrieval projections do not overwrite previous effective values until new results are published.
	//
	// example:
	//
	// [{"key":"department","value":"engineering"}]
	Metadata []*GetAssetResponseBodyDataMetadata `json:"metadata,omitempty" xml:"metadata,omitempty" type:"Repeated"`
	// The default name is the uploaded file name. You can modify the display name by calling UpdateAsset.
	//
	// example:
	//
	// guide.pdf
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// Indicates whether the published result is available. This value is true if a published version exists and the asset is neither disabled nor deleted. This value may still be true if re-chunking or editing fails, and is false if the initial processing fails.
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
	// The current upload or processing status of the document. Upload, rebuild, and chunk body editing are all polled through GetAsset. PENDING indicates waiting for processing, PROCESSING indicates processing in progress, COMPLETED indicates that publication is finished, and FAILED indicates final failure with lastError returned. This does not represent the result of a specific historical request. No readable result is available if the first processing fails. During overwrite upload, rebuild, or editing, and after failure, the published result remains readable if the enabled and deletion statuses allow it.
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

func (s GetAssetResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetAssetResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetAssetResponseBodyData) GetAssetId() *string {
	return s.AssetId
}

func (s *GetAssetResponseBodyData) GetAudioChunkCount() *int32 {
	return s.AudioChunkCount
}

func (s *GetAssetResponseBodyData) GetChunkConfiguration() *GetAssetResponseBodyDataChunkConfiguration {
	return s.ChunkConfiguration
}

func (s *GetAssetResponseBodyData) GetChunkCount() *int32 {
	return s.ChunkCount
}

func (s *GetAssetResponseBodyData) GetContentType() *string {
	return s.ContentType
}

func (s *GetAssetResponseBodyData) GetCreatedAt() *string {
	return s.CreatedAt
}

func (s *GetAssetResponseBodyData) GetDurationMs() *int64 {
	return s.DurationMs
}

func (s *GetAssetResponseBodyData) GetEnabled() *bool {
	return s.Enabled
}

func (s *GetAssetResponseBodyData) GetFileName() *string {
	return s.FileName
}

func (s *GetAssetResponseBodyData) GetImageChunkCount() *int32 {
	return s.ImageChunkCount
}

func (s *GetAssetResponseBodyData) GetKnowledgeBaseId() *string {
	return s.KnowledgeBaseId
}

func (s *GetAssetResponseBodyData) GetLastError() *GetAssetResponseBodyDataLastError {
	return s.LastError
}

func (s *GetAssetResponseBodyData) GetMetadata() []*GetAssetResponseBodyDataMetadata {
	return s.Metadata
}

func (s *GetAssetResponseBodyData) GetName() *string {
	return s.Name
}

func (s *GetAssetResponseBodyData) GetPublishedResultAvailable() *bool {
	return s.PublishedResultAvailable
}

func (s *GetAssetResponseBodyData) GetSizeBytes() *int64 {
	return s.SizeBytes
}

func (s *GetAssetResponseBodyData) GetSourceModifiedTime() *int64 {
	return s.SourceModifiedTime
}

func (s *GetAssetResponseBodyData) GetSourceType() *string {
	return s.SourceType
}

func (s *GetAssetResponseBodyData) GetSourceUri() *string {
	return s.SourceUri
}

func (s *GetAssetResponseBodyData) GetStatus() *string {
	return s.Status
}

func (s *GetAssetResponseBodyData) GetTags() []*string {
	return s.Tags
}

func (s *GetAssetResponseBodyData) GetUpdatedAt() *string {
	return s.UpdatedAt
}

func (s *GetAssetResponseBodyData) GetVideoChunkCount() *int32 {
	return s.VideoChunkCount
}

func (s *GetAssetResponseBodyData) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *GetAssetResponseBodyData) SetAssetId(v string) *GetAssetResponseBodyData {
	s.AssetId = &v
	return s
}

func (s *GetAssetResponseBodyData) SetAudioChunkCount(v int32) *GetAssetResponseBodyData {
	s.AudioChunkCount = &v
	return s
}

func (s *GetAssetResponseBodyData) SetChunkConfiguration(v *GetAssetResponseBodyDataChunkConfiguration) *GetAssetResponseBodyData {
	s.ChunkConfiguration = v
	return s
}

func (s *GetAssetResponseBodyData) SetChunkCount(v int32) *GetAssetResponseBodyData {
	s.ChunkCount = &v
	return s
}

func (s *GetAssetResponseBodyData) SetContentType(v string) *GetAssetResponseBodyData {
	s.ContentType = &v
	return s
}

func (s *GetAssetResponseBodyData) SetCreatedAt(v string) *GetAssetResponseBodyData {
	s.CreatedAt = &v
	return s
}

func (s *GetAssetResponseBodyData) SetDurationMs(v int64) *GetAssetResponseBodyData {
	s.DurationMs = &v
	return s
}

func (s *GetAssetResponseBodyData) SetEnabled(v bool) *GetAssetResponseBodyData {
	s.Enabled = &v
	return s
}

func (s *GetAssetResponseBodyData) SetFileName(v string) *GetAssetResponseBodyData {
	s.FileName = &v
	return s
}

func (s *GetAssetResponseBodyData) SetImageChunkCount(v int32) *GetAssetResponseBodyData {
	s.ImageChunkCount = &v
	return s
}

func (s *GetAssetResponseBodyData) SetKnowledgeBaseId(v string) *GetAssetResponseBodyData {
	s.KnowledgeBaseId = &v
	return s
}

func (s *GetAssetResponseBodyData) SetLastError(v *GetAssetResponseBodyDataLastError) *GetAssetResponseBodyData {
	s.LastError = v
	return s
}

func (s *GetAssetResponseBodyData) SetMetadata(v []*GetAssetResponseBodyDataMetadata) *GetAssetResponseBodyData {
	s.Metadata = v
	return s
}

func (s *GetAssetResponseBodyData) SetName(v string) *GetAssetResponseBodyData {
	s.Name = &v
	return s
}

func (s *GetAssetResponseBodyData) SetPublishedResultAvailable(v bool) *GetAssetResponseBodyData {
	s.PublishedResultAvailable = &v
	return s
}

func (s *GetAssetResponseBodyData) SetSizeBytes(v int64) *GetAssetResponseBodyData {
	s.SizeBytes = &v
	return s
}

func (s *GetAssetResponseBodyData) SetSourceModifiedTime(v int64) *GetAssetResponseBodyData {
	s.SourceModifiedTime = &v
	return s
}

func (s *GetAssetResponseBodyData) SetSourceType(v string) *GetAssetResponseBodyData {
	s.SourceType = &v
	return s
}

func (s *GetAssetResponseBodyData) SetSourceUri(v string) *GetAssetResponseBodyData {
	s.SourceUri = &v
	return s
}

func (s *GetAssetResponseBodyData) SetStatus(v string) *GetAssetResponseBodyData {
	s.Status = &v
	return s
}

func (s *GetAssetResponseBodyData) SetTags(v []*string) *GetAssetResponseBodyData {
	s.Tags = v
	return s
}

func (s *GetAssetResponseBodyData) SetUpdatedAt(v string) *GetAssetResponseBodyData {
	s.UpdatedAt = &v
	return s
}

func (s *GetAssetResponseBodyData) SetVideoChunkCount(v int32) *GetAssetResponseBodyData {
	s.VideoChunkCount = &v
	return s
}

func (s *GetAssetResponseBodyData) SetWorkspaceId(v string) *GetAssetResponseBodyData {
	s.WorkspaceId = &v
	return s
}

func (s *GetAssetResponseBodyData) Validate() error {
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

type GetAssetResponseBodyDataChunkConfiguration struct {
	// Required when the strategy is BY_HEADING. The value ranges from 1 to 6. Headings at or above this level are used as boundaries. Deeper headings are retained in the body text. Overlong sections fall back to paragraph or sentence splitting. Documents without headings fall back to intelligent splitting. This parameter is ignored for other strategies and is validated by the backend based on the strategy.
	//
	// example:
	//
	// 2
	HeadingLevel *int32 `json:"headingLevel,omitempty" xml:"headingLevel,omitempty"`
	// The value ranges from 1 to 6000 characters. This follows the character length metric of EB and is not the number of tokens. If omitted, the server default value is used.
	//
	// example:
	//
	// 512
	MaxChunkSize *int32 `json:"maxChunkSize,omitempty" xml:"maxChunkSize,omitempty"`
	// Effective only when the strategy is BY_LENGTH. The unit is characters, and the default value is 0. The valid value must be greater than or equal to 0 and less than the effective maxChunkSize. The total length after overlapping must not exceed the maximum chunk size. This parameter is ignored for other strategies and is validated by the backend based on the strategy.
	//
	// example:
	//
	// 40
	OverlapSize *int32 `json:"overlapSize,omitempty" xml:"overlapSize,omitempty"`
	// The text preprocessing rules applied before splitting.
	PreprocessRules *GetAssetResponseBodyDataChunkConfigurationPreprocessRules `json:"preprocessRules,omitempty" xml:"preprocessRules,omitempty" type:"Struct"`
	// Required and non-empty when the strategy is BY_SEPARATOR. The separator is matched as a whole literal string without using regular expressions. This parameter is ignored for other strategies.
	//
	// example:
	//
	// \n\n
	Separator *string `json:"separator,omitempty" xml:"separator,omitempty"`
	// Returns the saved chunking strategy. AUTO indicates automatic chunking, and BY_SEPARATOR indicates chunking by separator. BY_LENGTH and BY_HEADING are returned only for backward compatibility with historical configurations. Only AUTO and BY_SEPARATOR are accepted when creating or updating configurations in the first phase.
	//
	// This parameter is required.
	//
	// example:
	//
	// AUTO
	Strategy *string `json:"strategy,omitempty" xml:"strategy,omitempty"`
}

func (s GetAssetResponseBodyDataChunkConfiguration) String() string {
	return dara.Prettify(s)
}

func (s GetAssetResponseBodyDataChunkConfiguration) GoString() string {
	return s.String()
}

func (s *GetAssetResponseBodyDataChunkConfiguration) GetHeadingLevel() *int32 {
	return s.HeadingLevel
}

func (s *GetAssetResponseBodyDataChunkConfiguration) GetMaxChunkSize() *int32 {
	return s.MaxChunkSize
}

func (s *GetAssetResponseBodyDataChunkConfiguration) GetOverlapSize() *int32 {
	return s.OverlapSize
}

func (s *GetAssetResponseBodyDataChunkConfiguration) GetPreprocessRules() *GetAssetResponseBodyDataChunkConfigurationPreprocessRules {
	return s.PreprocessRules
}

func (s *GetAssetResponseBodyDataChunkConfiguration) GetSeparator() *string {
	return s.Separator
}

func (s *GetAssetResponseBodyDataChunkConfiguration) GetStrategy() *string {
	return s.Strategy
}

func (s *GetAssetResponseBodyDataChunkConfiguration) SetHeadingLevel(v int32) *GetAssetResponseBodyDataChunkConfiguration {
	s.HeadingLevel = &v
	return s
}

func (s *GetAssetResponseBodyDataChunkConfiguration) SetMaxChunkSize(v int32) *GetAssetResponseBodyDataChunkConfiguration {
	s.MaxChunkSize = &v
	return s
}

func (s *GetAssetResponseBodyDataChunkConfiguration) SetOverlapSize(v int32) *GetAssetResponseBodyDataChunkConfiguration {
	s.OverlapSize = &v
	return s
}

func (s *GetAssetResponseBodyDataChunkConfiguration) SetPreprocessRules(v *GetAssetResponseBodyDataChunkConfigurationPreprocessRules) *GetAssetResponseBodyDataChunkConfiguration {
	s.PreprocessRules = v
	return s
}

func (s *GetAssetResponseBodyDataChunkConfiguration) SetSeparator(v string) *GetAssetResponseBodyDataChunkConfiguration {
	s.Separator = &v
	return s
}

func (s *GetAssetResponseBodyDataChunkConfiguration) SetStrategy(v string) *GetAssetResponseBodyDataChunkConfiguration {
	s.Strategy = &v
	return s
}

func (s *GetAssetResponseBodyDataChunkConfiguration) Validate() error {
	if s.PreprocessRules != nil {
		if err := s.PreprocessRules.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetAssetResponseBodyDataChunkConfigurationPreprocessRules struct {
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

func (s GetAssetResponseBodyDataChunkConfigurationPreprocessRules) String() string {
	return dara.Prettify(s)
}

func (s GetAssetResponseBodyDataChunkConfigurationPreprocessRules) GoString() string {
	return s.String()
}

func (s *GetAssetResponseBodyDataChunkConfigurationPreprocessRules) GetRemoveUrlsAndEmails() *bool {
	return s.RemoveUrlsAndEmails
}

func (s *GetAssetResponseBodyDataChunkConfigurationPreprocessRules) GetReplaceConsecutiveWhitespace() *bool {
	return s.ReplaceConsecutiveWhitespace
}

func (s *GetAssetResponseBodyDataChunkConfigurationPreprocessRules) SetRemoveUrlsAndEmails(v bool) *GetAssetResponseBodyDataChunkConfigurationPreprocessRules {
	s.RemoveUrlsAndEmails = &v
	return s
}

func (s *GetAssetResponseBodyDataChunkConfigurationPreprocessRules) SetReplaceConsecutiveWhitespace(v bool) *GetAssetResponseBodyDataChunkConfigurationPreprocessRules {
	s.ReplaceConsecutiveWhitespace = &v
	return s
}

func (s *GetAssetResponseBodyDataChunkConfigurationPreprocessRules) Validate() error {
	return dara.Validate(s)
}

type GetAssetResponseBodyDataLastError struct {
	// The stable product error code. Internal task identifiers, stack traces, or storage addresses are not returned.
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

func (s GetAssetResponseBodyDataLastError) String() string {
	return dara.Prettify(s)
}

func (s GetAssetResponseBodyDataLastError) GoString() string {
	return s.String()
}

func (s *GetAssetResponseBodyDataLastError) GetCode() *string {
	return s.Code
}

func (s *GetAssetResponseBodyDataLastError) GetMessage() *string {
	return s.Message
}

func (s *GetAssetResponseBodyDataLastError) SetCode(v string) *GetAssetResponseBodyDataLastError {
	s.Code = &v
	return s
}

func (s *GetAssetResponseBodyDataLastError) SetMessage(v string) *GetAssetResponseBodyDataLastError {
	s.Message = &v
	return s
}

func (s *GetAssetResponseBodyDataLastError) Validate() error {
	return dara.Validate(s)
}

type GetAssetResponseBodyDataMetadata struct {
	// The field name declared in metadataSchema. It must be unique within the same request. Fixed-value and system variable fields are generated by the server and cannot be overwritten by clients.
	//
	// This parameter is required.
	//
	// example:
	//
	// department
	Key *string `json:"key,omitempty" xml:"key,omitempty"`
	// The string parsed according to the schema type. Omitting the field or providing an empty value during upload indicates that it is unassigned and populated by the schema. In UpdateAsset, omitting the field, setting it to null, or providing an empty string deletes the key, while unsubmitted keys remain unchanged. DATETIME accepts ISO 8601 with a time zone, yyyy-MM-dd HH:mm:ss, or yyyy-MM-dd.
	//
	// example:
	//
	// engineering
	Value *string `json:"value,omitempty" xml:"value,omitempty"`
}

func (s GetAssetResponseBodyDataMetadata) String() string {
	return dara.Prettify(s)
}

func (s GetAssetResponseBodyDataMetadata) GoString() string {
	return s.String()
}

func (s *GetAssetResponseBodyDataMetadata) GetKey() *string {
	return s.Key
}

func (s *GetAssetResponseBodyDataMetadata) GetValue() *string {
	return s.Value
}

func (s *GetAssetResponseBodyDataMetadata) SetKey(v string) *GetAssetResponseBodyDataMetadata {
	s.Key = &v
	return s
}

func (s *GetAssetResponseBodyDataMetadata) SetValue(v string) *GetAssetResponseBodyDataMetadata {
	s.Value = &v
	return s
}

func (s *GetAssetResponseBodyDataMetadata) Validate() error {
	return dara.Validate(s)
}

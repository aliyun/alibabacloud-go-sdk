// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUploadProtectedOriginalResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *UploadProtectedOriginalResponseBody
	GetCode() *string
	SetData(v *UploadProtectedOriginalResponseBodyData) *UploadProtectedOriginalResponseBody
	GetData() *UploadProtectedOriginalResponseBodyData
	SetHttpStatusCode(v int32) *UploadProtectedOriginalResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *UploadProtectedOriginalResponseBody
	GetMessage() *string
	SetRequestId(v string) *UploadProtectedOriginalResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *UploadProtectedOriginalResponseBody
	GetSuccess() *bool
}

type UploadProtectedOriginalResponseBody struct {
	// Returns SUCCESS if the request succeeds, or the corresponding error code if the request fails.
	//
	// example:
	//
	// SUCCESS
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The registered original and its current processing status. ORIGINAL_STORED indicates that the original is saved but the processing result is not published.
	Data *UploadProtectedOriginalResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The HTTP status code returned for the request.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"httpStatusCode,omitempty" xml:"httpStatusCode,omitempty"`
	// The processing result of the request. If the request fails, check the cause in combination with the code.
	//
	// example:
	//
	// success
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// The unique identifier of the request. Provide this ID when troubleshooting issues.
	//
	// example:
	//
	// A4B61D85-7B55-4CE2-A1AC-117D60F34026
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// Indicates whether the request is successful. Returns true if the request succeeds. After a successful upload, call ProcessProtectedOriginal to submit a processing task.
	//
	// example:
	//
	// true
	Success *bool `json:"success,omitempty" xml:"success,omitempty"`
}

func (s UploadProtectedOriginalResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UploadProtectedOriginalResponseBody) GoString() string {
	return s.String()
}

func (s *UploadProtectedOriginalResponseBody) GetCode() *string {
	return s.Code
}

func (s *UploadProtectedOriginalResponseBody) GetData() *UploadProtectedOriginalResponseBodyData {
	return s.Data
}

func (s *UploadProtectedOriginalResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *UploadProtectedOriginalResponseBody) GetMessage() *string {
	return s.Message
}

func (s *UploadProtectedOriginalResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UploadProtectedOriginalResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *UploadProtectedOriginalResponseBody) SetCode(v string) *UploadProtectedOriginalResponseBody {
	s.Code = &v
	return s
}

func (s *UploadProtectedOriginalResponseBody) SetData(v *UploadProtectedOriginalResponseBodyData) *UploadProtectedOriginalResponseBody {
	s.Data = v
	return s
}

func (s *UploadProtectedOriginalResponseBody) SetHttpStatusCode(v int32) *UploadProtectedOriginalResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *UploadProtectedOriginalResponseBody) SetMessage(v string) *UploadProtectedOriginalResponseBody {
	s.Message = &v
	return s
}

func (s *UploadProtectedOriginalResponseBody) SetRequestId(v string) *UploadProtectedOriginalResponseBody {
	s.RequestId = &v
	return s
}

func (s *UploadProtectedOriginalResponseBody) SetSuccess(v bool) *UploadProtectedOriginalResponseBody {
	s.Success = &v
	return s
}

func (s *UploadProtectedOriginalResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UploadProtectedOriginalResponseBodyData struct {
	// The stable ID of the asset. You can specify it during creation. If assetId is not specified but clientToken is provided, the platform stably derives it based on the resource scope and clientToken. If neither is provided, a new asset is created for each request. Setting overwrite=true allows you to register a new upload session for the same asset, and the old published version continues to be used before the new result is published.
	//
	// example:
	//
	// asset-001
	AssetId *string `json:"assetId,omitempty" xml:"assetId,omitempty"`
	// The effective chunk configuration used for the current asset processing. The explicit configuration uploaded takes precedence over the knowledge base default value. Subsequent modifications to the knowledge base configuration do not change this snapshot.
	ChunkConfiguration *UploadProtectedOriginalResponseBodyDataChunkConfiguration `json:"chunkConfiguration,omitempty" xml:"chunkConfiguration,omitempty" type:"Struct"`
	// The total number of chunks in the currently published result. The value is 0 before the first publication. The published result is still counted during re-chunking or editing.
	//
	// example:
	//
	// 20
	ChunkCount *int32 `json:"chunkCount,omitempty" xml:"chunkCount,omitempty"`
	// The MIME type of the uploaded original for the asset.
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
	// Specifies whether the asset is enabled. If disabled, the asset is excluded from regular viewing, retrieval, and downloading. Management APIs are still subject to management permissions.
	//
	// example:
	//
	// true
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
	// The file name of the currently uploaded original. Modifying the display name does not change this value.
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
	LastError *UploadProtectedOriginalResponseBodyDataLastError `json:"lastError,omitempty" xml:"lastError,omitempty" type:"Struct"`
	// The complete list of effective metadata key-value pairs, including constants and system variable results. Patches involving retrieval projection do not overwrite old effective values before new results are published.
	//
	// example:
	//
	// [{"key":"department","value":"engineering"}]
	Metadata []*UploadProtectedOriginalResponseBodyDataMetadata `json:"metadata,omitempty" xml:"metadata,omitempty" type:"Repeated"`
	// The default value is the uploaded file name. You can call UpdateAsset to modify the display name.
	//
	// example:
	//
	// guide.pdf
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// Indicates whether the published result is available. The value is true if a published version exists and the asset is not disabled or deleted. The value may still be true if re-chunking or editing fails, and is false if the first processing fails.
	//
	// example:
	//
	// true
	PublishedResultAvailable *bool `json:"publishedResultAvailable,omitempty" xml:"publishedResultAvailable,omitempty"`
	// The size of the current original in bytes. This parameter is not returned before the upload is confirmed. After confirmation, the actual size verified by OSS HEAD is returned.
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
	// The asset import channel, such as UPLOAD or OSS. This parameter is recorded by the platform based on the trusted access path and is not used to grant access permissions.
	//
	// example:
	//
	// UPLOAD
	SourceType *string `json:"sourceType,omitempty" xml:"sourceType,omitempty"`
	// The URI of the original source. This parameter is used only for tracing. It does not authorize downloads or trigger server-side fetching.
	//
	// example:
	//
	// oss://source-bucket/path/guide.pdf
	SourceUri *string `json:"sourceUri,omitempty" xml:"sourceUri,omitempty"`
	// The current upload or processing status of the document. Upload, rebuild, and chunk body editing are all polled through GetAsset. PENDING indicates waiting for processing, PROCESSING indicates processing, COMPLETED indicates that the publication is complete, and FAILED indicates that the final processing failed and lastError is returned. This parameter does not indicate the result of a historical request. No readable result is available if the first processing fails. During overwrite upload, rebuild, or editing, and after a failure, the published result remains readable if the enabled and deleted statuses allow.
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

func (s UploadProtectedOriginalResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s UploadProtectedOriginalResponseBodyData) GoString() string {
	return s.String()
}

func (s *UploadProtectedOriginalResponseBodyData) GetAssetId() *string {
	return s.AssetId
}

func (s *UploadProtectedOriginalResponseBodyData) GetChunkConfiguration() *UploadProtectedOriginalResponseBodyDataChunkConfiguration {
	return s.ChunkConfiguration
}

func (s *UploadProtectedOriginalResponseBodyData) GetChunkCount() *int32 {
	return s.ChunkCount
}

func (s *UploadProtectedOriginalResponseBodyData) GetContentType() *string {
	return s.ContentType
}

func (s *UploadProtectedOriginalResponseBodyData) GetCreatedAt() *string {
	return s.CreatedAt
}

func (s *UploadProtectedOriginalResponseBodyData) GetEnabled() *bool {
	return s.Enabled
}

func (s *UploadProtectedOriginalResponseBodyData) GetFileName() *string {
	return s.FileName
}

func (s *UploadProtectedOriginalResponseBodyData) GetKnowledgeBaseId() *string {
	return s.KnowledgeBaseId
}

func (s *UploadProtectedOriginalResponseBodyData) GetLastError() *UploadProtectedOriginalResponseBodyDataLastError {
	return s.LastError
}

func (s *UploadProtectedOriginalResponseBodyData) GetMetadata() []*UploadProtectedOriginalResponseBodyDataMetadata {
	return s.Metadata
}

func (s *UploadProtectedOriginalResponseBodyData) GetName() *string {
	return s.Name
}

func (s *UploadProtectedOriginalResponseBodyData) GetPublishedResultAvailable() *bool {
	return s.PublishedResultAvailable
}

func (s *UploadProtectedOriginalResponseBodyData) GetSizeBytes() *int64 {
	return s.SizeBytes
}

func (s *UploadProtectedOriginalResponseBodyData) GetSourceModifiedTime() *int64 {
	return s.SourceModifiedTime
}

func (s *UploadProtectedOriginalResponseBodyData) GetSourceType() *string {
	return s.SourceType
}

func (s *UploadProtectedOriginalResponseBodyData) GetSourceUri() *string {
	return s.SourceUri
}

func (s *UploadProtectedOriginalResponseBodyData) GetStatus() *string {
	return s.Status
}

func (s *UploadProtectedOriginalResponseBodyData) GetUpdatedAt() *string {
	return s.UpdatedAt
}

func (s *UploadProtectedOriginalResponseBodyData) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *UploadProtectedOriginalResponseBodyData) SetAssetId(v string) *UploadProtectedOriginalResponseBodyData {
	s.AssetId = &v
	return s
}

func (s *UploadProtectedOriginalResponseBodyData) SetChunkConfiguration(v *UploadProtectedOriginalResponseBodyDataChunkConfiguration) *UploadProtectedOriginalResponseBodyData {
	s.ChunkConfiguration = v
	return s
}

func (s *UploadProtectedOriginalResponseBodyData) SetChunkCount(v int32) *UploadProtectedOriginalResponseBodyData {
	s.ChunkCount = &v
	return s
}

func (s *UploadProtectedOriginalResponseBodyData) SetContentType(v string) *UploadProtectedOriginalResponseBodyData {
	s.ContentType = &v
	return s
}

func (s *UploadProtectedOriginalResponseBodyData) SetCreatedAt(v string) *UploadProtectedOriginalResponseBodyData {
	s.CreatedAt = &v
	return s
}

func (s *UploadProtectedOriginalResponseBodyData) SetEnabled(v bool) *UploadProtectedOriginalResponseBodyData {
	s.Enabled = &v
	return s
}

func (s *UploadProtectedOriginalResponseBodyData) SetFileName(v string) *UploadProtectedOriginalResponseBodyData {
	s.FileName = &v
	return s
}

func (s *UploadProtectedOriginalResponseBodyData) SetKnowledgeBaseId(v string) *UploadProtectedOriginalResponseBodyData {
	s.KnowledgeBaseId = &v
	return s
}

func (s *UploadProtectedOriginalResponseBodyData) SetLastError(v *UploadProtectedOriginalResponseBodyDataLastError) *UploadProtectedOriginalResponseBodyData {
	s.LastError = v
	return s
}

func (s *UploadProtectedOriginalResponseBodyData) SetMetadata(v []*UploadProtectedOriginalResponseBodyDataMetadata) *UploadProtectedOriginalResponseBodyData {
	s.Metadata = v
	return s
}

func (s *UploadProtectedOriginalResponseBodyData) SetName(v string) *UploadProtectedOriginalResponseBodyData {
	s.Name = &v
	return s
}

func (s *UploadProtectedOriginalResponseBodyData) SetPublishedResultAvailable(v bool) *UploadProtectedOriginalResponseBodyData {
	s.PublishedResultAvailable = &v
	return s
}

func (s *UploadProtectedOriginalResponseBodyData) SetSizeBytes(v int64) *UploadProtectedOriginalResponseBodyData {
	s.SizeBytes = &v
	return s
}

func (s *UploadProtectedOriginalResponseBodyData) SetSourceModifiedTime(v int64) *UploadProtectedOriginalResponseBodyData {
	s.SourceModifiedTime = &v
	return s
}

func (s *UploadProtectedOriginalResponseBodyData) SetSourceType(v string) *UploadProtectedOriginalResponseBodyData {
	s.SourceType = &v
	return s
}

func (s *UploadProtectedOriginalResponseBodyData) SetSourceUri(v string) *UploadProtectedOriginalResponseBodyData {
	s.SourceUri = &v
	return s
}

func (s *UploadProtectedOriginalResponseBodyData) SetStatus(v string) *UploadProtectedOriginalResponseBodyData {
	s.Status = &v
	return s
}

func (s *UploadProtectedOriginalResponseBodyData) SetUpdatedAt(v string) *UploadProtectedOriginalResponseBodyData {
	s.UpdatedAt = &v
	return s
}

func (s *UploadProtectedOriginalResponseBodyData) SetWorkspaceId(v string) *UploadProtectedOriginalResponseBodyData {
	s.WorkspaceId = &v
	return s
}

func (s *UploadProtectedOriginalResponseBodyData) Validate() error {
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

type UploadProtectedOriginalResponseBodyDataChunkConfiguration struct {
	// This parameter is required when the strategy is BY_HEADING, and the value ranges from 1 to 6. Headings at or below this level are used as boundaries. Deeper headings are retained in the body text. Overlong sections fall back to paragraphs or sentences. Documents without headings fall back to intelligent chunking. This parameter is ignored for other strategies and is verified by the backend based on the strategy.
	//
	// example:
	//
	// 2
	HeadingLevel *int32 `json:"headingLevel,omitempty" xml:"headingLevel,omitempty"`
	// The value ranges from 1 to 6000 characters. It follows the character length caliber of EB and is not the number of tokens. If this parameter is omitted, the server default value is used.
	//
	// example:
	//
	// 512
	MaxChunkSize *int32 `json:"maxChunkSize,omitempty" xml:"maxChunkSize,omitempty"`
	// This parameter takes effect only when the strategy is BY_LENGTH. The unit is characters, and the default value is 0. The valid value must be greater than or equal to 0 and less than the valid maxChunkSize. The length after overlapping still does not exceed the maximum chunk length. This parameter is ignored for other strategies and is verified by the backend based on the strategy.
	//
	// example:
	//
	// 40
	OverlapSize *int32 `json:"overlapSize,omitempty" xml:"overlapSize,omitempty"`
	// The text preprocessing rules before chunking.
	PreprocessRules *UploadProtectedOriginalResponseBodyDataChunkConfigurationPreprocessRules `json:"preprocessRules,omitempty" xml:"preprocessRules,omitempty" type:"Struct"`
	// This parameter is required and cannot be empty when the strategy is BY_SEPARATOR. It matches the entire literal string without using regular expressions. This parameter is ignored for other strategies.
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

func (s UploadProtectedOriginalResponseBodyDataChunkConfiguration) String() string {
	return dara.Prettify(s)
}

func (s UploadProtectedOriginalResponseBodyDataChunkConfiguration) GoString() string {
	return s.String()
}

func (s *UploadProtectedOriginalResponseBodyDataChunkConfiguration) GetHeadingLevel() *int32 {
	return s.HeadingLevel
}

func (s *UploadProtectedOriginalResponseBodyDataChunkConfiguration) GetMaxChunkSize() *int32 {
	return s.MaxChunkSize
}

func (s *UploadProtectedOriginalResponseBodyDataChunkConfiguration) GetOverlapSize() *int32 {
	return s.OverlapSize
}

func (s *UploadProtectedOriginalResponseBodyDataChunkConfiguration) GetPreprocessRules() *UploadProtectedOriginalResponseBodyDataChunkConfigurationPreprocessRules {
	return s.PreprocessRules
}

func (s *UploadProtectedOriginalResponseBodyDataChunkConfiguration) GetSeparator() *string {
	return s.Separator
}

func (s *UploadProtectedOriginalResponseBodyDataChunkConfiguration) GetStrategy() *string {
	return s.Strategy
}

func (s *UploadProtectedOriginalResponseBodyDataChunkConfiguration) SetHeadingLevel(v int32) *UploadProtectedOriginalResponseBodyDataChunkConfiguration {
	s.HeadingLevel = &v
	return s
}

func (s *UploadProtectedOriginalResponseBodyDataChunkConfiguration) SetMaxChunkSize(v int32) *UploadProtectedOriginalResponseBodyDataChunkConfiguration {
	s.MaxChunkSize = &v
	return s
}

func (s *UploadProtectedOriginalResponseBodyDataChunkConfiguration) SetOverlapSize(v int32) *UploadProtectedOriginalResponseBodyDataChunkConfiguration {
	s.OverlapSize = &v
	return s
}

func (s *UploadProtectedOriginalResponseBodyDataChunkConfiguration) SetPreprocessRules(v *UploadProtectedOriginalResponseBodyDataChunkConfigurationPreprocessRules) *UploadProtectedOriginalResponseBodyDataChunkConfiguration {
	s.PreprocessRules = v
	return s
}

func (s *UploadProtectedOriginalResponseBodyDataChunkConfiguration) SetSeparator(v string) *UploadProtectedOriginalResponseBodyDataChunkConfiguration {
	s.Separator = &v
	return s
}

func (s *UploadProtectedOriginalResponseBodyDataChunkConfiguration) SetStrategy(v string) *UploadProtectedOriginalResponseBodyDataChunkConfiguration {
	s.Strategy = &v
	return s
}

func (s *UploadProtectedOriginalResponseBodyDataChunkConfiguration) Validate() error {
	if s.PreprocessRules != nil {
		if err := s.PreprocessRules.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UploadProtectedOriginalResponseBodyDataChunkConfigurationPreprocessRules struct {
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

func (s UploadProtectedOriginalResponseBodyDataChunkConfigurationPreprocessRules) String() string {
	return dara.Prettify(s)
}

func (s UploadProtectedOriginalResponseBodyDataChunkConfigurationPreprocessRules) GoString() string {
	return s.String()
}

func (s *UploadProtectedOriginalResponseBodyDataChunkConfigurationPreprocessRules) GetRemoveUrlsAndEmails() *bool {
	return s.RemoveUrlsAndEmails
}

func (s *UploadProtectedOriginalResponseBodyDataChunkConfigurationPreprocessRules) GetReplaceConsecutiveWhitespace() *bool {
	return s.ReplaceConsecutiveWhitespace
}

func (s *UploadProtectedOriginalResponseBodyDataChunkConfigurationPreprocessRules) SetRemoveUrlsAndEmails(v bool) *UploadProtectedOriginalResponseBodyDataChunkConfigurationPreprocessRules {
	s.RemoveUrlsAndEmails = &v
	return s
}

func (s *UploadProtectedOriginalResponseBodyDataChunkConfigurationPreprocessRules) SetReplaceConsecutiveWhitespace(v bool) *UploadProtectedOriginalResponseBodyDataChunkConfigurationPreprocessRules {
	s.ReplaceConsecutiveWhitespace = &v
	return s
}

func (s *UploadProtectedOriginalResponseBodyDataChunkConfigurationPreprocessRules) Validate() error {
	return dara.Validate(s)
}

type UploadProtectedOriginalResponseBodyDataLastError struct {
	// The stable product error code. Internal task identifiers, stacks, or storage addresses are not returned.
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

func (s UploadProtectedOriginalResponseBodyDataLastError) String() string {
	return dara.Prettify(s)
}

func (s UploadProtectedOriginalResponseBodyDataLastError) GoString() string {
	return s.String()
}

func (s *UploadProtectedOriginalResponseBodyDataLastError) GetCode() *string {
	return s.Code
}

func (s *UploadProtectedOriginalResponseBodyDataLastError) GetMessage() *string {
	return s.Message
}

func (s *UploadProtectedOriginalResponseBodyDataLastError) SetCode(v string) *UploadProtectedOriginalResponseBodyDataLastError {
	s.Code = &v
	return s
}

func (s *UploadProtectedOriginalResponseBodyDataLastError) SetMessage(v string) *UploadProtectedOriginalResponseBodyDataLastError {
	s.Message = &v
	return s
}

func (s *UploadProtectedOriginalResponseBodyDataLastError) Validate() error {
	return dara.Validate(s)
}

type UploadProtectedOriginalResponseBodyDataMetadata struct {
	// The field name declared in metadataSchema. It cannot be duplicated in the same request. Fixed value and system variable fields are generated by the server and cannot be overwritten by customers.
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

func (s UploadProtectedOriginalResponseBodyDataMetadata) String() string {
	return dara.Prettify(s)
}

func (s UploadProtectedOriginalResponseBodyDataMetadata) GoString() string {
	return s.String()
}

func (s *UploadProtectedOriginalResponseBodyDataMetadata) GetKey() *string {
	return s.Key
}

func (s *UploadProtectedOriginalResponseBodyDataMetadata) GetValue() *string {
	return s.Value
}

func (s *UploadProtectedOriginalResponseBodyDataMetadata) SetKey(v string) *UploadProtectedOriginalResponseBodyDataMetadata {
	s.Key = &v
	return s
}

func (s *UploadProtectedOriginalResponseBodyDataMetadata) SetValue(v string) *UploadProtectedOriginalResponseBodyDataMetadata {
	s.Value = &v
	return s
}

func (s *UploadProtectedOriginalResponseBodyDataMetadata) Validate() error {
	return dara.Validate(s)
}

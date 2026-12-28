// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateKnowledgeBaseRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBody(v *UpdateKnowledgeBaseRequestBody) *UpdateKnowledgeBaseRequest
	GetBody() *UpdateKnowledgeBaseRequestBody
	SetClientToken(v string) *UpdateKnowledgeBaseRequest
	GetClientToken() *string
}

type UpdateKnowledgeBaseRequest struct {
	// Provide at least one field to be updated. Unprovided fields remain unchanged. For the description field, passing an empty string clears the description, while omitting it leaves the description unmodified.
	//
	// This parameter is required.
	Body *UpdateKnowledgeBaseRequestBody `json:"body,omitempty" xml:"body,omitempty" type:"Struct"`
	// Optional. For the same knowledge base, a retry with the same clientToken and identical update content returns the accepted result without further modification. If the content differs, an IdempotencyConflict error is returned.
	//
	// example:
	//
	// kb-update-001
	ClientToken *string `json:"clientToken,omitempty" xml:"clientToken,omitempty"`
}

func (s UpdateKnowledgeBaseRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateKnowledgeBaseRequest) GoString() string {
	return s.String()
}

func (s *UpdateKnowledgeBaseRequest) GetBody() *UpdateKnowledgeBaseRequestBody {
	return s.Body
}

func (s *UpdateKnowledgeBaseRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *UpdateKnowledgeBaseRequest) SetBody(v *UpdateKnowledgeBaseRequestBody) *UpdateKnowledgeBaseRequest {
	s.Body = v
	return s
}

func (s *UpdateKnowledgeBaseRequest) SetClientToken(v string) *UpdateKnowledgeBaseRequest {
	s.ClientToken = &v
	return s
}

func (s *UpdateKnowledgeBaseRequest) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateKnowledgeBaseRequestBody struct {
	// Deprecated
	//
	// The valid configuration with parsed default values. Affects only subsequently newly uploaded or explicitly reprocessed assets.
	ChunkConfiguration *UpdateKnowledgeBaseRequestBodyChunkConfiguration `json:"chunkConfiguration,omitempty" xml:"chunkConfiguration,omitempty" type:"Struct"`
	// The description of the knowledge base.
	//
	// if can be null:
	// true
	//
	// example:
	//
	// Product documentation knowledge base
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// Modifiable only in custom mode (CUSTOM). multimodal.text.chunkConfiguration sets the text chunking rules, multimodal.image.chunkStrategy sets the image chunking method, and chunkStrategy and segmentSeconds under multimodal.audio or multimodal.video set the audio or video chunking method and duration.
	Multimodal *UpdateKnowledgeBaseRequestBodyMultimodal `json:"multimodal,omitempty" xml:"multimodal,omitempty" type:"Struct"`
	// The updated name of the knowledge base.
	//
	// example:
	//
	// product-docs-v2
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The default search configuration at the knowledge base level. Updates take effect immediately for subsequent search requests. If omitted, the configuration is not modified.
	SearchConfiguration *UpdateKnowledgeBaseRequestBodySearchConfiguration `json:"searchConfiguration,omitempty" xml:"searchConfiguration,omitempty" type:"Struct"`
}

func (s UpdateKnowledgeBaseRequestBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateKnowledgeBaseRequestBody) GoString() string {
	return s.String()
}

func (s *UpdateKnowledgeBaseRequestBody) GetChunkConfiguration() *UpdateKnowledgeBaseRequestBodyChunkConfiguration {
	return s.ChunkConfiguration
}

func (s *UpdateKnowledgeBaseRequestBody) GetDescription() *string {
	return s.Description
}

func (s *UpdateKnowledgeBaseRequestBody) GetMultimodal() *UpdateKnowledgeBaseRequestBodyMultimodal {
	return s.Multimodal
}

func (s *UpdateKnowledgeBaseRequestBody) GetName() *string {
	return s.Name
}

func (s *UpdateKnowledgeBaseRequestBody) GetSearchConfiguration() *UpdateKnowledgeBaseRequestBodySearchConfiguration {
	return s.SearchConfiguration
}

func (s *UpdateKnowledgeBaseRequestBody) SetChunkConfiguration(v *UpdateKnowledgeBaseRequestBodyChunkConfiguration) *UpdateKnowledgeBaseRequestBody {
	s.ChunkConfiguration = v
	return s
}

func (s *UpdateKnowledgeBaseRequestBody) SetDescription(v string) *UpdateKnowledgeBaseRequestBody {
	s.Description = &v
	return s
}

func (s *UpdateKnowledgeBaseRequestBody) SetMultimodal(v *UpdateKnowledgeBaseRequestBodyMultimodal) *UpdateKnowledgeBaseRequestBody {
	s.Multimodal = v
	return s
}

func (s *UpdateKnowledgeBaseRequestBody) SetName(v string) *UpdateKnowledgeBaseRequestBody {
	s.Name = &v
	return s
}

func (s *UpdateKnowledgeBaseRequestBody) SetSearchConfiguration(v *UpdateKnowledgeBaseRequestBodySearchConfiguration) *UpdateKnowledgeBaseRequestBody {
	s.SearchConfiguration = v
	return s
}

func (s *UpdateKnowledgeBaseRequestBody) Validate() error {
	if s.ChunkConfiguration != nil {
		if err := s.ChunkConfiguration.Validate(); err != nil {
			return err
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

type UpdateKnowledgeBaseRequestBodyChunkConfiguration struct {
	// Required under BY_HEADING, with a range of 1 to 6. Headings at or above this level serve as boundaries. Deeper headings are retained in the body text. Overlong sections fall back to paragraph or sentence chunking. Documents without headings fall back to intelligent chunking. Ignored for other strategies and validated by the backend according to the strategy.
	//
	// example:
	//
	// 2
	HeadingLevel *int32 `json:"headingLevel,omitempty" xml:"headingLevel,omitempty"`
	// Ranges from 1 to 6000 characters, following the character length metric of EB, not the token count. If omitted, the server-side default value is used.
	//
	// example:
	//
	// 512
	MaxChunkSize *int32 `json:"maxChunkSize,omitempty" xml:"maxChunkSize,omitempty"`
	// Applicable only to BY_LENGTH, in characters, with a default of 0. The valid value must be greater than or equal to 0 and less than the valid maxChunkSize, ensuring the total length after overlapping does not exceed the maximum chunk size. Ignored for other strategies and validated by the backend according to the strategy.
	//
	// example:
	//
	// 40
	OverlapSize *int32 `json:"overlapSize,omitempty" xml:"overlapSize,omitempty"`
	// The text preprocessing rules applied before chunking.
	PreprocessRules *UpdateKnowledgeBaseRequestBodyChunkConfigurationPreprocessRules `json:"preprocessRules,omitempty" xml:"preprocessRules,omitempty" type:"Struct"`
	// Required and non-empty under BY_SEPARATOR. Matches the literal string as a whole without using regular expressions. Ignored for other strategies.
	//
	// example:
	//
	// \n\n
	Separator *string `json:"separator,omitempty" xml:"separator,omitempty"`
	// Returns the saved chunking strategy. AUTO indicates automatic chunking, and BY_SEPARATOR indicates chunking by separator. BY_LENGTH and BY_HEADING are returned only for backward compatibility with historical configurations. Only AUTO and BY_SEPARATOR are accepted in phase 1 when creating or updating configurations.
	//
	// This parameter is required.
	//
	// example:
	//
	// AUTO
	Strategy *string `json:"strategy,omitempty" xml:"strategy,omitempty"`
}

func (s UpdateKnowledgeBaseRequestBodyChunkConfiguration) String() string {
	return dara.Prettify(s)
}

func (s UpdateKnowledgeBaseRequestBodyChunkConfiguration) GoString() string {
	return s.String()
}

func (s *UpdateKnowledgeBaseRequestBodyChunkConfiguration) GetHeadingLevel() *int32 {
	return s.HeadingLevel
}

func (s *UpdateKnowledgeBaseRequestBodyChunkConfiguration) GetMaxChunkSize() *int32 {
	return s.MaxChunkSize
}

func (s *UpdateKnowledgeBaseRequestBodyChunkConfiguration) GetOverlapSize() *int32 {
	return s.OverlapSize
}

func (s *UpdateKnowledgeBaseRequestBodyChunkConfiguration) GetPreprocessRules() *UpdateKnowledgeBaseRequestBodyChunkConfigurationPreprocessRules {
	return s.PreprocessRules
}

func (s *UpdateKnowledgeBaseRequestBodyChunkConfiguration) GetSeparator() *string {
	return s.Separator
}

func (s *UpdateKnowledgeBaseRequestBodyChunkConfiguration) GetStrategy() *string {
	return s.Strategy
}

func (s *UpdateKnowledgeBaseRequestBodyChunkConfiguration) SetHeadingLevel(v int32) *UpdateKnowledgeBaseRequestBodyChunkConfiguration {
	s.HeadingLevel = &v
	return s
}

func (s *UpdateKnowledgeBaseRequestBodyChunkConfiguration) SetMaxChunkSize(v int32) *UpdateKnowledgeBaseRequestBodyChunkConfiguration {
	s.MaxChunkSize = &v
	return s
}

func (s *UpdateKnowledgeBaseRequestBodyChunkConfiguration) SetOverlapSize(v int32) *UpdateKnowledgeBaseRequestBodyChunkConfiguration {
	s.OverlapSize = &v
	return s
}

func (s *UpdateKnowledgeBaseRequestBodyChunkConfiguration) SetPreprocessRules(v *UpdateKnowledgeBaseRequestBodyChunkConfigurationPreprocessRules) *UpdateKnowledgeBaseRequestBodyChunkConfiguration {
	s.PreprocessRules = v
	return s
}

func (s *UpdateKnowledgeBaseRequestBodyChunkConfiguration) SetSeparator(v string) *UpdateKnowledgeBaseRequestBodyChunkConfiguration {
	s.Separator = &v
	return s
}

func (s *UpdateKnowledgeBaseRequestBodyChunkConfiguration) SetStrategy(v string) *UpdateKnowledgeBaseRequestBodyChunkConfiguration {
	s.Strategy = &v
	return s
}

func (s *UpdateKnowledgeBaseRequestBodyChunkConfiguration) Validate() error {
	if s.PreprocessRules != nil {
		if err := s.PreprocessRules.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateKnowledgeBaseRequestBodyChunkConfigurationPreprocessRules struct {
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

func (s UpdateKnowledgeBaseRequestBodyChunkConfigurationPreprocessRules) String() string {
	return dara.Prettify(s)
}

func (s UpdateKnowledgeBaseRequestBodyChunkConfigurationPreprocessRules) GoString() string {
	return s.String()
}

func (s *UpdateKnowledgeBaseRequestBodyChunkConfigurationPreprocessRules) GetRemoveUrlsAndEmails() *bool {
	return s.RemoveUrlsAndEmails
}

func (s *UpdateKnowledgeBaseRequestBodyChunkConfigurationPreprocessRules) GetReplaceConsecutiveWhitespace() *bool {
	return s.ReplaceConsecutiveWhitespace
}

func (s *UpdateKnowledgeBaseRequestBodyChunkConfigurationPreprocessRules) SetRemoveUrlsAndEmails(v bool) *UpdateKnowledgeBaseRequestBodyChunkConfigurationPreprocessRules {
	s.RemoveUrlsAndEmails = &v
	return s
}

func (s *UpdateKnowledgeBaseRequestBodyChunkConfigurationPreprocessRules) SetReplaceConsecutiveWhitespace(v bool) *UpdateKnowledgeBaseRequestBodyChunkConfigurationPreprocessRules {
	s.ReplaceConsecutiveWhitespace = &v
	return s
}

func (s *UpdateKnowledgeBaseRequestBodyChunkConfigurationPreprocessRules) Validate() error {
	return dara.Validate(s)
}

type UpdateKnowledgeBaseRequestBodyMultimodal struct {
	// The audio chunking method or duration can be modified only when the assetTypes of the knowledge base includes AUDIO.
	Audio *UpdateKnowledgeBaseRequestBodyMultimodalAudio `json:"audio,omitempty" xml:"audio,omitempty" type:"Struct"`
	// Modifies the chunking method for inline and standalone images in documents.
	Image *UpdateKnowledgeBaseRequestBodyMultimodalImage `json:"image,omitempty" xml:"image,omitempty" type:"Struct"`
	// Modifies the default text chunking configuration for documents.
	Text *UpdateKnowledgeBaseRequestBodyMultimodalText `json:"text,omitempty" xml:"text,omitempty" type:"Struct"`
	// The video chunking method or duration can be modified only when the assetTypes of the knowledge base includes VIDEO.
	Video *UpdateKnowledgeBaseRequestBodyMultimodalVideo `json:"video,omitempty" xml:"video,omitempty" type:"Struct"`
}

func (s UpdateKnowledgeBaseRequestBodyMultimodal) String() string {
	return dara.Prettify(s)
}

func (s UpdateKnowledgeBaseRequestBodyMultimodal) GoString() string {
	return s.String()
}

func (s *UpdateKnowledgeBaseRequestBodyMultimodal) GetAudio() *UpdateKnowledgeBaseRequestBodyMultimodalAudio {
	return s.Audio
}

func (s *UpdateKnowledgeBaseRequestBodyMultimodal) GetImage() *UpdateKnowledgeBaseRequestBodyMultimodalImage {
	return s.Image
}

func (s *UpdateKnowledgeBaseRequestBodyMultimodal) GetText() *UpdateKnowledgeBaseRequestBodyMultimodalText {
	return s.Text
}

func (s *UpdateKnowledgeBaseRequestBodyMultimodal) GetVideo() *UpdateKnowledgeBaseRequestBodyMultimodalVideo {
	return s.Video
}

func (s *UpdateKnowledgeBaseRequestBodyMultimodal) SetAudio(v *UpdateKnowledgeBaseRequestBodyMultimodalAudio) *UpdateKnowledgeBaseRequestBodyMultimodal {
	s.Audio = v
	return s
}

func (s *UpdateKnowledgeBaseRequestBodyMultimodal) SetImage(v *UpdateKnowledgeBaseRequestBodyMultimodalImage) *UpdateKnowledgeBaseRequestBodyMultimodal {
	s.Image = v
	return s
}

func (s *UpdateKnowledgeBaseRequestBodyMultimodal) SetText(v *UpdateKnowledgeBaseRequestBodyMultimodalText) *UpdateKnowledgeBaseRequestBodyMultimodal {
	s.Text = v
	return s
}

func (s *UpdateKnowledgeBaseRequestBodyMultimodal) SetVideo(v *UpdateKnowledgeBaseRequestBodyMultimodalVideo) *UpdateKnowledgeBaseRequestBodyMultimodal {
	s.Video = v
	return s
}

func (s *UpdateKnowledgeBaseRequestBodyMultimodal) Validate() error {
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

type UpdateKnowledgeBaseRequestBodyMultimodalAudio struct {
	// AUTO chunks automatically based on audio content. FIXED_DURATION chunks by a fixed duration. If omitted, the current chunking method is retained.
	//
	// example:
	//
	// FIXED_DURATION
	ChunkStrategy *string `json:"chunkStrategy,omitempty" xml:"chunkStrategy,omitempty"`
	// An integer ranging from 1 to 600, in seconds. This parameter must be specified when switching to FIXED_DURATION. If currently chunking by a fixed duration, this parameter can be modified independently. This parameter cannot be passed when using AUTO.
	//
	// example:
	//
	// 6
	SegmentSeconds *int32 `json:"segmentSeconds,omitempty" xml:"segmentSeconds,omitempty"`
}

func (s UpdateKnowledgeBaseRequestBodyMultimodalAudio) String() string {
	return dara.Prettify(s)
}

func (s UpdateKnowledgeBaseRequestBodyMultimodalAudio) GoString() string {
	return s.String()
}

func (s *UpdateKnowledgeBaseRequestBodyMultimodalAudio) GetChunkStrategy() *string {
	return s.ChunkStrategy
}

func (s *UpdateKnowledgeBaseRequestBodyMultimodalAudio) GetSegmentSeconds() *int32 {
	return s.SegmentSeconds
}

func (s *UpdateKnowledgeBaseRequestBodyMultimodalAudio) SetChunkStrategy(v string) *UpdateKnowledgeBaseRequestBodyMultimodalAudio {
	s.ChunkStrategy = &v
	return s
}

func (s *UpdateKnowledgeBaseRequestBodyMultimodalAudio) SetSegmentSeconds(v int32) *UpdateKnowledgeBaseRequestBodyMultimodalAudio {
	s.SegmentSeconds = &v
	return s
}

func (s *UpdateKnowledgeBaseRequestBodyMultimodalAudio) Validate() error {
	return dara.Validate(s)
}

type UpdateKnowledgeBaseRequestBodyMultimodalImage struct {
	// AUTO allows the system to chunk automatically. SINGLE_IMAGE creates one chunk per image.
	//
	// example:
	//
	// SINGLE_IMAGE
	ChunkStrategy *string `json:"chunkStrategy,omitempty" xml:"chunkStrategy,omitempty"`
}

func (s UpdateKnowledgeBaseRequestBodyMultimodalImage) String() string {
	return dara.Prettify(s)
}

func (s UpdateKnowledgeBaseRequestBodyMultimodalImage) GoString() string {
	return s.String()
}

func (s *UpdateKnowledgeBaseRequestBodyMultimodalImage) GetChunkStrategy() *string {
	return s.ChunkStrategy
}

func (s *UpdateKnowledgeBaseRequestBodyMultimodalImage) SetChunkStrategy(v string) *UpdateKnowledgeBaseRequestBodyMultimodalImage {
	s.ChunkStrategy = &v
	return s
}

func (s *UpdateKnowledgeBaseRequestBodyMultimodalImage) Validate() error {
	return dara.Validate(s)
}

type UpdateKnowledgeBaseRequestBodyMultimodalText struct {
	// The default chunking configuration for documents. Modifiable only in custom mode.
	ChunkConfiguration *UpdateKnowledgeBaseRequestBodyMultimodalTextChunkConfiguration `json:"chunkConfiguration,omitempty" xml:"chunkConfiguration,omitempty" type:"Struct"`
}

func (s UpdateKnowledgeBaseRequestBodyMultimodalText) String() string {
	return dara.Prettify(s)
}

func (s UpdateKnowledgeBaseRequestBodyMultimodalText) GoString() string {
	return s.String()
}

func (s *UpdateKnowledgeBaseRequestBodyMultimodalText) GetChunkConfiguration() *UpdateKnowledgeBaseRequestBodyMultimodalTextChunkConfiguration {
	return s.ChunkConfiguration
}

func (s *UpdateKnowledgeBaseRequestBodyMultimodalText) SetChunkConfiguration(v *UpdateKnowledgeBaseRequestBodyMultimodalTextChunkConfiguration) *UpdateKnowledgeBaseRequestBodyMultimodalText {
	s.ChunkConfiguration = v
	return s
}

func (s *UpdateKnowledgeBaseRequestBodyMultimodalText) Validate() error {
	if s.ChunkConfiguration != nil {
		if err := s.ChunkConfiguration.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateKnowledgeBaseRequestBodyMultimodalTextChunkConfiguration struct {
	// Applicable only to BY_HEADING. The heading level ranges from 1 to 6. Headings with a level number less than or equal to this value serve as chunk boundaries.
	//
	// example:
	//
	// 2
	HeadingLevel *int32 `json:"headingLevel,omitempty" xml:"headingLevel,omitempty"`
	// The maximum number of characters per chunk ranges from 1 to 6000, with a default of 512.
	//
	// example:
	//
	// 1024
	MaxChunkSize *int32 `json:"maxChunkSize,omitempty" xml:"maxChunkSize,omitempty"`
	// Applicable only to BY_LENGTH. The number of overlapping characters between adjacent chunks. The value must be greater than or equal to 0 and less than maxChunkSize. Defaults to 0.
	//
	// example:
	//
	// 40
	OverlapSize *int32 `json:"overlapSize,omitempty" xml:"overlapSize,omitempty"`
	// The text preprocessing rules applied before chunking.
	PreprocessRules *UpdateKnowledgeBaseRequestBodyMultimodalTextChunkConfigurationPreprocessRules `json:"preprocessRules,omitempty" xml:"preprocessRules,omitempty" type:"Struct"`
	// Required and non-empty under BY_SEPARATOR. Matches the literal string as a whole without using regular expressions. Ignored for other strategies.
	//
	// example:
	//
	// \n\n
	Separator *string `json:"separator,omitempty" xml:"separator,omitempty"`
	// Defaults to AUTO if omitted, which chunks content automatically. BY_SEPARATOR indicates chunking by separator.
	//
	// example:
	//
	// AUTO
	Strategy *string `json:"strategy,omitempty" xml:"strategy,omitempty"`
}

func (s UpdateKnowledgeBaseRequestBodyMultimodalTextChunkConfiguration) String() string {
	return dara.Prettify(s)
}

func (s UpdateKnowledgeBaseRequestBodyMultimodalTextChunkConfiguration) GoString() string {
	return s.String()
}

func (s *UpdateKnowledgeBaseRequestBodyMultimodalTextChunkConfiguration) GetHeadingLevel() *int32 {
	return s.HeadingLevel
}

func (s *UpdateKnowledgeBaseRequestBodyMultimodalTextChunkConfiguration) GetMaxChunkSize() *int32 {
	return s.MaxChunkSize
}

func (s *UpdateKnowledgeBaseRequestBodyMultimodalTextChunkConfiguration) GetOverlapSize() *int32 {
	return s.OverlapSize
}

func (s *UpdateKnowledgeBaseRequestBodyMultimodalTextChunkConfiguration) GetPreprocessRules() *UpdateKnowledgeBaseRequestBodyMultimodalTextChunkConfigurationPreprocessRules {
	return s.PreprocessRules
}

func (s *UpdateKnowledgeBaseRequestBodyMultimodalTextChunkConfiguration) GetSeparator() *string {
	return s.Separator
}

func (s *UpdateKnowledgeBaseRequestBodyMultimodalTextChunkConfiguration) GetStrategy() *string {
	return s.Strategy
}

func (s *UpdateKnowledgeBaseRequestBodyMultimodalTextChunkConfiguration) SetHeadingLevel(v int32) *UpdateKnowledgeBaseRequestBodyMultimodalTextChunkConfiguration {
	s.HeadingLevel = &v
	return s
}

func (s *UpdateKnowledgeBaseRequestBodyMultimodalTextChunkConfiguration) SetMaxChunkSize(v int32) *UpdateKnowledgeBaseRequestBodyMultimodalTextChunkConfiguration {
	s.MaxChunkSize = &v
	return s
}

func (s *UpdateKnowledgeBaseRequestBodyMultimodalTextChunkConfiguration) SetOverlapSize(v int32) *UpdateKnowledgeBaseRequestBodyMultimodalTextChunkConfiguration {
	s.OverlapSize = &v
	return s
}

func (s *UpdateKnowledgeBaseRequestBodyMultimodalTextChunkConfiguration) SetPreprocessRules(v *UpdateKnowledgeBaseRequestBodyMultimodalTextChunkConfigurationPreprocessRules) *UpdateKnowledgeBaseRequestBodyMultimodalTextChunkConfiguration {
	s.PreprocessRules = v
	return s
}

func (s *UpdateKnowledgeBaseRequestBodyMultimodalTextChunkConfiguration) SetSeparator(v string) *UpdateKnowledgeBaseRequestBodyMultimodalTextChunkConfiguration {
	s.Separator = &v
	return s
}

func (s *UpdateKnowledgeBaseRequestBodyMultimodalTextChunkConfiguration) SetStrategy(v string) *UpdateKnowledgeBaseRequestBodyMultimodalTextChunkConfiguration {
	s.Strategy = &v
	return s
}

func (s *UpdateKnowledgeBaseRequestBodyMultimodalTextChunkConfiguration) Validate() error {
	if s.PreprocessRules != nil {
		if err := s.PreprocessRules.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateKnowledgeBaseRequestBodyMultimodalTextChunkConfigurationPreprocessRules struct {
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

func (s UpdateKnowledgeBaseRequestBodyMultimodalTextChunkConfigurationPreprocessRules) String() string {
	return dara.Prettify(s)
}

func (s UpdateKnowledgeBaseRequestBodyMultimodalTextChunkConfigurationPreprocessRules) GoString() string {
	return s.String()
}

func (s *UpdateKnowledgeBaseRequestBodyMultimodalTextChunkConfigurationPreprocessRules) GetRemoveUrlsAndEmails() *bool {
	return s.RemoveUrlsAndEmails
}

func (s *UpdateKnowledgeBaseRequestBodyMultimodalTextChunkConfigurationPreprocessRules) GetReplaceConsecutiveWhitespace() *bool {
	return s.ReplaceConsecutiveWhitespace
}

func (s *UpdateKnowledgeBaseRequestBodyMultimodalTextChunkConfigurationPreprocessRules) SetRemoveUrlsAndEmails(v bool) *UpdateKnowledgeBaseRequestBodyMultimodalTextChunkConfigurationPreprocessRules {
	s.RemoveUrlsAndEmails = &v
	return s
}

func (s *UpdateKnowledgeBaseRequestBodyMultimodalTextChunkConfigurationPreprocessRules) SetReplaceConsecutiveWhitespace(v bool) *UpdateKnowledgeBaseRequestBodyMultimodalTextChunkConfigurationPreprocessRules {
	s.ReplaceConsecutiveWhitespace = &v
	return s
}

func (s *UpdateKnowledgeBaseRequestBodyMultimodalTextChunkConfigurationPreprocessRules) Validate() error {
	return dara.Validate(s)
}

type UpdateKnowledgeBaseRequestBodyMultimodalVideo struct {
	// AUTO chunks automatically based on video content. FIXED_DURATION chunks by a fixed duration. If omitted, the current chunking method is retained.
	//
	// example:
	//
	// FIXED_DURATION
	ChunkStrategy *string `json:"chunkStrategy,omitempty" xml:"chunkStrategy,omitempty"`
	// An integer ranging from 1 to 600, in seconds. This parameter must be specified when switching to FIXED_DURATION. If currently chunking by a fixed duration, this parameter can be modified independently. This parameter cannot be passed when using AUTO.
	//
	// example:
	//
	// 6
	SegmentSeconds *int32 `json:"segmentSeconds,omitempty" xml:"segmentSeconds,omitempty"`
}

func (s UpdateKnowledgeBaseRequestBodyMultimodalVideo) String() string {
	return dara.Prettify(s)
}

func (s UpdateKnowledgeBaseRequestBodyMultimodalVideo) GoString() string {
	return s.String()
}

func (s *UpdateKnowledgeBaseRequestBodyMultimodalVideo) GetChunkStrategy() *string {
	return s.ChunkStrategy
}

func (s *UpdateKnowledgeBaseRequestBodyMultimodalVideo) GetSegmentSeconds() *int32 {
	return s.SegmentSeconds
}

func (s *UpdateKnowledgeBaseRequestBodyMultimodalVideo) SetChunkStrategy(v string) *UpdateKnowledgeBaseRequestBodyMultimodalVideo {
	s.ChunkStrategy = &v
	return s
}

func (s *UpdateKnowledgeBaseRequestBodyMultimodalVideo) SetSegmentSeconds(v int32) *UpdateKnowledgeBaseRequestBodyMultimodalVideo {
	s.SegmentSeconds = &v
	return s
}

func (s *UpdateKnowledgeBaseRequestBodyMultimodalVideo) Validate() error {
	return dara.Validate(s)
}

type UpdateKnowledgeBaseRequestBodySearchConfiguration struct {
	// The search mode. KEYWORD indicates keyword retrieve, VECTOR indicates vector retrieve, and HYBRID indicates hybrid retrieve. The request parameter takes precedence over the knowledge base configuration. If neither is configured, HYBRID is used.
	//
	// example:
	//
	// HYBRID
	Mode *string `json:"mode,omitempty" xml:"mode,omitempty"`
	// The rank fusion algorithm. RRF indicates reciprocal rank fusion, and WEIGHTED indicates weighted normalization fusion. This parameter takes effect only in HYBRID mode. The default value is RRF.
	//
	// example:
	//
	// RRF
	RankAlgorithm *string `json:"rankAlgorithm,omitempty" xml:"rankAlgorithm,omitempty"`
	// Specifies whether to enable reranking by default. This parameter applies to all three search modes. If explicitly specified in the request, it overrides this configuration. If neither is configured, the default value is false.
	//
	// example:
	//
	// false
	RerankEnabled *bool `json:"rerankEnabled,omitempty" xml:"rerankEnabled,omitempty"`
	// The reranking model. Supported models include qwen3-rerank, qwen3.7-text-rerank, gte-rerank-v2, and qwen3-vl-rerank. The request parameter takes precedence over this configuration. If neither is configured, qwen3-rerank is used.
	//
	// example:
	//
	// qwen3-rerank
	RerankModel *string `json:"rerankModel,omitempty" xml:"rerankModel,omitempty"`
	// The k parameter for RRF. The default value is 60. The value must be greater than 0.
	//
	// example:
	//
	// 60
	RrfK *int32 `json:"rrfK,omitempty" xml:"rrfK,omitempty"`
	// The default number of results to return. A maximum of 100 results can be returned. The request parameter takes precedence over the knowledge base configuration. If neither is configured, 10 is used. The actual number of results may be less than this value after filtering by permissions and published versions.
	//
	// example:
	//
	// 20
	TopK *int32 `json:"topK,omitempty" xml:"topK,omitempty"`
	// The vector path weight for WEIGHTED fusion. The default value is 0.7. The keyword path weight is 1 minus this value.
	//
	// example:
	//
	// 0.7
	VectorWeight *float64 `json:"vectorWeight,omitempty" xml:"vectorWeight,omitempty"`
}

func (s UpdateKnowledgeBaseRequestBodySearchConfiguration) String() string {
	return dara.Prettify(s)
}

func (s UpdateKnowledgeBaseRequestBodySearchConfiguration) GoString() string {
	return s.String()
}

func (s *UpdateKnowledgeBaseRequestBodySearchConfiguration) GetMode() *string {
	return s.Mode
}

func (s *UpdateKnowledgeBaseRequestBodySearchConfiguration) GetRankAlgorithm() *string {
	return s.RankAlgorithm
}

func (s *UpdateKnowledgeBaseRequestBodySearchConfiguration) GetRerankEnabled() *bool {
	return s.RerankEnabled
}

func (s *UpdateKnowledgeBaseRequestBodySearchConfiguration) GetRerankModel() *string {
	return s.RerankModel
}

func (s *UpdateKnowledgeBaseRequestBodySearchConfiguration) GetRrfK() *int32 {
	return s.RrfK
}

func (s *UpdateKnowledgeBaseRequestBodySearchConfiguration) GetTopK() *int32 {
	return s.TopK
}

func (s *UpdateKnowledgeBaseRequestBodySearchConfiguration) GetVectorWeight() *float64 {
	return s.VectorWeight
}

func (s *UpdateKnowledgeBaseRequestBodySearchConfiguration) SetMode(v string) *UpdateKnowledgeBaseRequestBodySearchConfiguration {
	s.Mode = &v
	return s
}

func (s *UpdateKnowledgeBaseRequestBodySearchConfiguration) SetRankAlgorithm(v string) *UpdateKnowledgeBaseRequestBodySearchConfiguration {
	s.RankAlgorithm = &v
	return s
}

func (s *UpdateKnowledgeBaseRequestBodySearchConfiguration) SetRerankEnabled(v bool) *UpdateKnowledgeBaseRequestBodySearchConfiguration {
	s.RerankEnabled = &v
	return s
}

func (s *UpdateKnowledgeBaseRequestBodySearchConfiguration) SetRerankModel(v string) *UpdateKnowledgeBaseRequestBodySearchConfiguration {
	s.RerankModel = &v
	return s
}

func (s *UpdateKnowledgeBaseRequestBodySearchConfiguration) SetRrfK(v int32) *UpdateKnowledgeBaseRequestBodySearchConfiguration {
	s.RrfK = &v
	return s
}

func (s *UpdateKnowledgeBaseRequestBodySearchConfiguration) SetTopK(v int32) *UpdateKnowledgeBaseRequestBodySearchConfiguration {
	s.TopK = &v
	return s
}

func (s *UpdateKnowledgeBaseRequestBodySearchConfiguration) SetVectorWeight(v float64) *UpdateKnowledgeBaseRequestBodySearchConfiguration {
	s.VectorWeight = &v
	return s
}

func (s *UpdateKnowledgeBaseRequestBodySearchConfiguration) Validate() error {
	return dara.Validate(s)
}

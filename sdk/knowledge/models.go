package knowledge

type AddressableEntityRef struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type AnswerGenerationDocument struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
	Title   string `json:"title,omitempty"`
}

type AuthenticationProperties struct {
	Sharepoint *SharepointAuthenticationProperties `json:"sharepoint,omitempty"`
}

type BulkError struct {
	Code    string `json:"code,omitempty"`
	Message string `json:"message,omitempty"`
}

type BulkResponse struct {
	ErrorCount   int           `json:"errorCount,omitempty"`
	ErrorIndexes []int         `json:"errorIndexes,omitempty"`
	Results      []*BulkResult `json:"results,omitempty"`
}

type BulkResult struct {
	Entity map[string]any `json:"entity,omitempty"`
	Error  *BulkError     `json:"error,omitempty"`
}

type CategoryCreateRequest struct {
	Description      string `json:"description,omitempty"`
	ExternalId       string `json:"externalId,omitempty"`
	Id               string `json:"id,omitempty"`
	Name             string `json:"name,omitempty"`
	ParentCategoryId string `json:"parentCategoryId,omitempty"`
	SelfUri          string `json:"selfUri,omitempty"`
}

type CategoryReference struct {
	Id             string             `json:"id,omitempty"`
	Name           string             `json:"name,omitempty"`
	ParentCategory *CategoryReference `json:"parentCategory,omitempty"`
	SelfUri        string             `json:"selfUri,omitempty"`
}

type CategoryResponse struct {
	DateCreated    string                  `json:"dateCreated,omitempty"`
	DateModified   string                  `json:"dateModified,omitempty"`
	Description    string                  `json:"description,omitempty"`
	DocumentCount  int                     `json:"documentCount,omitempty"`
	ExternalId     string                  `json:"externalId,omitempty"`
	Id             string                  `json:"id,omitempty"`
	KnowledgeBase  *KnowledgeBaseReference `json:"knowledgeBase,omitempty"`
	Name           string                  `json:"name,omitempty"`
	ParentCategory *CategoryReference      `json:"parentCategory,omitempty"`
	SelfUri        string                  `json:"selfUri,omitempty"`
}

type CategoryResponseListing struct {
	Entities    []*CategoryResponse `json:"entities,omitempty"`
	NextUri     string              `json:"nextUri,omitempty"`
	PreviousUri string              `json:"previousUri,omitempty"`
	SelfUri     string              `json:"selfUri,omitempty"`
}

type CategoryUpdateRequest struct {
	Description      string `json:"description,omitempty"`
	ExternalId       string `json:"externalId,omitempty"`
	Id               string `json:"id,omitempty"`
	Name             string `json:"name,omitempty"`
	ParentCategoryId string `json:"parentCategoryId,omitempty"`
	SelfUri          string `json:"selfUri,omitempty"`
}

type ChunkSearchRegisterRequest struct {
	Answered        bool              `json:"answered,omitempty"`
	SelectedAnswers []*SelectedAnswer `json:"selectedAnswers,omitempty"`
	SessionId       string            `json:"sessionId,omitempty"`
}

type ConnectionCreateRequest struct {
	IntegrationId string `json:"integrationId,omitempty"`
	Name          string `json:"name,omitempty"`
	RedirectUrl   string `json:"redirectUrl,omitempty"`
}

type ConnectionCreateResponse struct {
	AuthenticationProperties *AuthenticationProperties      `json:"authenticationProperties,omitempty"`
	CreatedBy                *UserReference                 `json:"createdBy,omitempty"`
	DateCreated              string                         `json:"dateCreated,omitempty"`
	DateModified             string                         `json:"dateModified,omitempty"`
	Id                       string                         `json:"id,omitempty"`
	Integration              *KnowledgeIntegrationReference `json:"integration,omitempty"`
	ModifiedBy               *UserReference                 `json:"modifiedBy,omitempty"`
	Name                     string                         `json:"name,omitempty"`
	SelfUri                  string                         `json:"selfUri,omitempty"`
	Status                   string                         `json:"status,omitempty"`
	Type                     string                         `json:"type,omitempty"`
}

type ConnectionListing struct {
	Entities []*ConnectionResponse `json:"entities,omitempty"`
}

type ConnectionOption struct {
	Id   string `json:"id,omitempty"`
	Name string `json:"name,omitempty"`
}

type ConnectionOptionListing struct {
	Entities    []*ConnectionOption `json:"entities,omitempty"`
	NextUri     string              `json:"nextUri,omitempty"`
	PreviousUri string              `json:"previousUri,omitempty"`
	SelfUri     string              `json:"selfUri,omitempty"`
}

type ConnectionResponse struct {
	AuthenticationProperties *AuthenticationProperties      `json:"authenticationProperties,omitempty"`
	CreatedBy                *UserReference                 `json:"createdBy,omitempty"`
	DateCreated              string                         `json:"dateCreated,omitempty"`
	DateExpiry               string                         `json:"dateExpiry,omitempty"`
	DateModified             string                         `json:"dateModified,omitempty"`
	Error                    *ErrorBody                     `json:"error,omitempty"`
	Id                       string                         `json:"id,omitempty"`
	Integration              *KnowledgeIntegrationReference `json:"integration,omitempty"`
	ModifiedBy               *UserReference                 `json:"modifiedBy,omitempty"`
	Name                     string                         `json:"name,omitempty"`
	SelfUri                  string                         `json:"selfUri,omitempty"`
	Status                   string                         `json:"status,omitempty"`
	Type                     string                         `json:"type,omitempty"`
}

type ConnectionUpdateRequest struct {
	Code             string `json:"code,omitempty"`
	Error            string `json:"error,omitempty"`
	ErrorDescription string `json:"errorDescription,omitempty"`
}

type CreateUploadSourceUrlJobRequest struct {
	UploadUrl string `json:"uploadUrl,omitempty"`
}

type CreateUploadSourceUrlJobResponse struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type Detail struct {
	EntityId   string `json:"entityId,omitempty"`
	EntityName string `json:"entityName,omitempty"`
	ErrorCode  string `json:"errorCode,omitempty"`
	FieldName  string `json:"fieldName,omitempty"`
}

type DocumentBody struct {
	Blocks []*DocumentBodyBlock `json:"blocks,omitempty"`
}

type DocumentBodyBlock struct {
	Image     *DocumentBodyImage     `json:"image,omitempty"`
	List      *DocumentBodyList      `json:"list,omitempty"`
	Paragraph *DocumentBodyParagraph `json:"paragraph,omitempty"`
	Table     *DocumentBodyTable     `json:"table,omitempty"`
	Type      string                 `json:"type,omitempty"`
	Video     *DocumentBodyVideo     `json:"video,omitempty"`
}

type DocumentBodyBlockWithHighlight struct {
	Image     *DocumentBodyImage                  `json:"image,omitempty"`
	List      *DocumentBodyListWithHighlight      `json:"list,omitempty"`
	Paragraph *DocumentBodyParagraphWithHighlight `json:"paragraph,omitempty"`
	Table     *DocumentBodyTableWithHighlight     `json:"table,omitempty"`
	Type      string                              `json:"type,omitempty"`
	Video     *DocumentBodyVideo                  `json:"video,omitempty"`
}

type DocumentBodyImage struct {
	Hyperlink  string                       `json:"hyperlink,omitempty"`
	Properties *DocumentBodyImageProperties `json:"properties,omitempty"`
	Url        string                       `json:"url,omitempty"`
}

type DocumentBodyImageProperties struct {
	Align           string                 `json:"align,omitempty"`
	AltText         string                 `json:"altText,omitempty"`
	BackgroundColor string                 `json:"backgroundColor,omitempty"`
	Indentation     float32                `json:"indentation,omitempty"`
	Width           float32                `json:"width,omitempty"`
	WidthWithUnit   *DocumentElementLength `json:"widthWithUnit,omitempty"`
}

type DocumentBodyList struct {
	Blocks     []*DocumentBodyListBlock         `json:"blocks,omitempty"`
	Properties *DocumentBodyListBlockProperties `json:"properties,omitempty"`
}

type DocumentBodyListBlock struct {
	Blocks     []*DocumentListContentBlock     `json:"blocks,omitempty"`
	Properties *DocumentBodyListItemProperties `json:"properties,omitempty"`
	Type       string                          `json:"type,omitempty"`
}

type DocumentBodyListBlockProperties struct {
	OrderedType   string `json:"orderedType,omitempty"`
	UnorderedType string `json:"unorderedType,omitempty"`
}

type DocumentBodyListBlockWithHighlight struct {
	Blocks     []*DocumentListContentBlockWithHighlight `json:"blocks,omitempty"`
	Properties *DocumentBodyListItemProperties          `json:"properties,omitempty"`
	Type       string                                   `json:"type,omitempty"`
}

type DocumentBodyListItemProperties struct {
	Align           string  `json:"align,omitempty"`
	BackgroundColor string  `json:"backgroundColor,omitempty"`
	FontSize        string  `json:"fontSize,omitempty"`
	FontType        string  `json:"fontType,omitempty"`
	Indentation     float32 `json:"indentation,omitempty"`
	OrderedType     string  `json:"orderedType,omitempty"`
	TextColor       string  `json:"textColor,omitempty"`
	UnorderedType   string  `json:"unorderedType,omitempty"`
}

type DocumentBodyListWithHighlight struct {
	Blocks     []*DocumentBodyListBlockWithHighlight `json:"blocks,omitempty"`
	Properties *DocumentBodyListBlockProperties      `json:"properties,omitempty"`
}

type DocumentBodyParagraph struct {
	Blocks     []*DocumentContentBlock          `json:"blocks,omitempty"`
	Properties *DocumentBodyParagraphProperties `json:"properties,omitempty"`
}

type DocumentBodyParagraphProperties struct {
	Align           string  `json:"align,omitempty"`
	BackgroundColor string  `json:"backgroundColor,omitempty"`
	FontSize        string  `json:"fontSize,omitempty"`
	FontType        string  `json:"fontType,omitempty"`
	Indentation     float32 `json:"indentation,omitempty"`
	TextColor       string  `json:"textColor,omitempty"`
}

type DocumentBodyParagraphWithHighlight struct {
	Blocks     []*DocumentContentBlockWithHighlight `json:"blocks,omitempty"`
	Properties *DocumentBodyParagraphProperties     `json:"properties,omitempty"`
}

type DocumentBodyTable struct {
	Properties *DocumentBodyTableProperties `json:"properties,omitempty"`
	Rows       []*DocumentBodyTableRowBlock `json:"rows,omitempty"`
}

type DocumentBodyTableCaptionBlock struct {
	Blocks []*DocumentBodyTableCaptionItem `json:"blocks,omitempty"`
}

type DocumentBodyTableCaptionItem struct {
	Image     *DocumentBodyImage     `json:"image,omitempty"`
	List      *DocumentBodyList      `json:"list,omitempty"`
	Paragraph *DocumentBodyParagraph `json:"paragraph,omitempty"`
	Text      *DocumentText          `json:"text,omitempty"`
	Type      string                 `json:"type,omitempty"`
	Video     *DocumentBodyVideo     `json:"video,omitempty"`
}

type DocumentBodyTableCellBlock struct {
	Blocks     []*DocumentTableContentBlock          `json:"blocks,omitempty"`
	Properties *DocumentBodyTableCellBlockProperties `json:"properties,omitempty"`
}

type DocumentBodyTableCellBlockProperties struct {
	BackgroundColor string                 `json:"backgroundColor,omitempty"`
	BorderColor     string                 `json:"borderColor,omitempty"`
	BorderStyle     string                 `json:"borderStyle,omitempty"`
	BorderWidth     float32                `json:"borderWidth,omitempty"`
	CellType        string                 `json:"cellType,omitempty"`
	ColSpan         int                    `json:"colSpan,omitempty"`
	Height          float32                `json:"height,omitempty"`
	HorizontalAlign string                 `json:"horizontalAlign,omitempty"`
	RowSpan         int                    `json:"rowSpan,omitempty"`
	Scope           string                 `json:"scope,omitempty"`
	VerticalAlign   string                 `json:"verticalAlign,omitempty"`
	Width           float32                `json:"width,omitempty"`
	WidthWithUnit   *DocumentElementLength `json:"widthWithUnit,omitempty"`
}

type DocumentBodyTableCellBlockWithHighlight struct {
	Blocks     []*DocumentTableContentBlockWithHighlight `json:"blocks,omitempty"`
	Properties *DocumentBodyTableCellBlockProperties     `json:"properties,omitempty"`
}

type DocumentBodyTableProperties struct {
	Alignment       string                         `json:"alignment,omitempty"`
	BackgroundColor string                         `json:"backgroundColor,omitempty"`
	BorderColor     string                         `json:"borderColor,omitempty"`
	BorderStyle     string                         `json:"borderStyle,omitempty"`
	BorderWidth     float32                        `json:"borderWidth,omitempty"`
	Caption         *DocumentBodyTableCaptionBlock `json:"caption,omitempty"`
	CellPadding     float32                        `json:"cellPadding,omitempty"`
	CellSpacing     float32                        `json:"cellSpacing,omitempty"`
	Height          float32                        `json:"height,omitempty"`
	Width           float32                        `json:"width,omitempty"`
	WidthWithUnit   *DocumentElementLength         `json:"widthWithUnit,omitempty"`
}

type DocumentBodyTableRowBlock struct {
	Cells      []*DocumentBodyTableCellBlock        `json:"cells,omitempty"`
	Properties *DocumentBodyTableRowBlockProperties `json:"properties,omitempty"`
}

type DocumentBodyTableRowBlockProperties struct {
	Alignment       string  `json:"alignment,omitempty"`
	BackgroundColor string  `json:"backgroundColor,omitempty"`
	BorderColor     string  `json:"borderColor,omitempty"`
	BorderStyle     string  `json:"borderStyle,omitempty"`
	Height          float32 `json:"height,omitempty"`
	RowType         string  `json:"rowType,omitempty"`
}

type DocumentBodyTableRowBlockWithHighlight struct {
	Cells      []*DocumentBodyTableCellBlockWithHighlight `json:"cells,omitempty"`
	Properties *DocumentBodyTableRowBlockProperties       `json:"properties,omitempty"`
}

type DocumentBodyTableWithHighlight struct {
	Properties *DocumentBodyTableProperties              `json:"properties,omitempty"`
	Rows       []*DocumentBodyTableRowBlockWithHighlight `json:"rows,omitempty"`
}

type DocumentBodyVideo struct {
	Properties *DocumentBodyVideoProperties `json:"properties,omitempty"`
	Url        string                       `json:"url,omitempty"`
}

type DocumentBodyVideoProperties struct {
	Align           string                 `json:"align,omitempty"`
	BackgroundColor string                 `json:"backgroundColor,omitempty"`
	Height          *DocumentElementLength `json:"height,omitempty"`
	Indentation     float32                `json:"indentation,omitempty"`
	Width           *DocumentElementLength `json:"width,omitempty"`
}

type DocumentBodyWithHighlight struct {
	Blocks []*DocumentBodyBlockWithHighlight `json:"blocks,omitempty"`
}

type DocumentChunkBlock struct {
	Confidence float32                 `json:"confidence,omitempty"`
	Document   *DocumentChunkReference `json:"document,omitempty"`
	Id         string                  `json:"id,omitempty"`
	Text       string                  `json:"text,omitempty"`
}

type DocumentChunkReference struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
	Title   string `json:"title,omitempty"`
}

type DocumentContentBlock struct {
	Image *DocumentBodyImage `json:"image,omitempty"`
	Text  *DocumentText      `json:"text,omitempty"`
	Type  string             `json:"type,omitempty"`
	Video *DocumentBodyVideo `json:"video,omitempty"`
}

type DocumentContentBlockWithHighlight struct {
	AnswerHighlight *DocumentContentHighlightIndex `json:"answerHighlight,omitempty"`
	Image           *DocumentBodyImage             `json:"image,omitempty"`
	Text            *DocumentText                  `json:"text,omitempty"`
	Type            string                         `json:"type,omitempty"`
	Video           *DocumentBodyVideo             `json:"video,omitempty"`
}

type DocumentContentHighlightIndex struct {
	EndIndex   int `json:"endIndex,omitempty"`
	StartIndex int `json:"startIndex,omitempty"`
}

type DocumentElementLength struct {
	Unit  string  `json:"unit,omitempty"`
	Value float32 `json:"value,omitempty"`
}

type DocumentListContentBlock struct {
	Image *DocumentBodyImage `json:"image,omitempty"`
	List  *DocumentBodyList  `json:"list,omitempty"`
	Text  *DocumentText      `json:"text,omitempty"`
	Type  string             `json:"type,omitempty"`
	Video *DocumentBodyVideo `json:"video,omitempty"`
}

type DocumentListContentBlockWithHighlight struct {
	AnswerHighlight *DocumentContentHighlightIndex `json:"answerHighlight,omitempty"`
	Image           *DocumentBodyImage             `json:"image,omitempty"`
	List            *DocumentBodyListWithHighlight `json:"list,omitempty"`
	Text            *DocumentText                  `json:"text,omitempty"`
	Type            string                         `json:"type,omitempty"`
	Video           *DocumentBodyVideo             `json:"video,omitempty"`
}

type DocumentQuery struct {
	Clauses  []*DocumentQueryClause `json:"clauses,omitempty"`
	Operator string                 `json:"operator,omitempty"`
}

type DocumentQueryClause struct {
	Operator   string                    `json:"operator,omitempty"`
	Predicates []*DocumentQueryPredicate `json:"predicates,omitempty"`
}

type DocumentQueryInterval struct {
	Field string `json:"field,omitempty"`
	Value string `json:"value,omitempty"`
}

type DocumentQueryPredicate struct {
	Fields []string `json:"fields,omitempty"`
	Type   string   `json:"type,omitempty"`
	Values []string `json:"values,omitempty"`
}

type DocumentTableContentBlock struct {
	Image     *DocumentBodyImage     `json:"image,omitempty"`
	List      *DocumentBodyList      `json:"list,omitempty"`
	Paragraph *DocumentBodyParagraph `json:"paragraph,omitempty"`
	Table     *DocumentBodyTable     `json:"table,omitempty"`
	Text      *DocumentText          `json:"text,omitempty"`
	Type      string                 `json:"type,omitempty"`
	Video     *DocumentBodyVideo     `json:"video,omitempty"`
}

type DocumentTableContentBlockWithHighlight struct {
	AnswerHighlight *DocumentContentHighlightIndex      `json:"answerHighlight,omitempty"`
	Image           *DocumentBodyImage                  `json:"image,omitempty"`
	List            *DocumentBodyListWithHighlight      `json:"list,omitempty"`
	Paragraph       *DocumentBodyParagraphWithHighlight `json:"paragraph,omitempty"`
	Table           *DocumentBodyTableWithHighlight     `json:"table,omitempty"`
	Text            *DocumentText                       `json:"text,omitempty"`
	Type            string                              `json:"type,omitempty"`
	Video           *DocumentBodyVideo                  `json:"video,omitempty"`
}

type DocumentText struct {
	Hyperlink  string                  `json:"hyperlink,omitempty"`
	Marks      []string                `json:"marks,omitempty"`
	Properties *DocumentTextProperties `json:"properties,omitempty"`
	Text       string                  `json:"text,omitempty"`
}

type DocumentTextProperties struct {
	BackgroundColor string `json:"backgroundColor,omitempty"`
	FontSize        string `json:"fontSize,omitempty"`
	TextColor       string `json:"textColor,omitempty"`
}

type DocumentVariationAnswer struct {
	Body            *DocumentBodyWithHighlight  `json:"body,omitempty"`
	Contexts        []*DocumentVariationContext `json:"contexts,omitempty"`
	DateCreated     string                      `json:"dateCreated,omitempty"`
	DateModified    string                      `json:"dateModified,omitempty"`
	Document        *KnowledgeDocumentReference `json:"document,omitempty"`
	DocumentVersion *AddressableEntityRef       `json:"documentVersion,omitempty"`
	Id              string                      `json:"id,omitempty"`
	Name            string                      `json:"name,omitempty"`
	Priority        int                         `json:"priority,omitempty"`
	SelfUri         string                      `json:"selfUri,omitempty"`
}

type DocumentVariationContext struct {
	Context *KnowledgeContextReference        `json:"context,omitempty"`
	Values  []*KnowledgeContextValueReference `json:"values,omitempty"`
}

type DocumentVariationQueryChunkBlock struct {
	Id   string `json:"id,omitempty"`
	Text string `json:"text,omitempty"`
}

type DocumentVariationRequest struct {
	Body            *DocumentBody               `json:"body,omitempty"`
	Contexts        []*DocumentVariationContext `json:"contexts,omitempty"`
	DateCreated     string                      `json:"dateCreated,omitempty"`
	DateModified    string                      `json:"dateModified,omitempty"`
	Document        *KnowledgeDocumentReference `json:"document,omitempty"`
	DocumentVersion *AddressableEntityRef       `json:"documentVersion,omitempty"`
	Id              string                      `json:"id,omitempty"`
	Name            string                      `json:"name,omitempty"`
	Priority        int                         `json:"priority,omitempty"`
	SelfUri         string                      `json:"selfUri,omitempty"`
}

type DocumentVariationResponse struct {
	Body            *DocumentBody               `json:"body,omitempty"`
	Contexts        []*DocumentVariationContext `json:"contexts,omitempty"`
	DateCreated     string                      `json:"dateCreated,omitempty"`
	DateModified    string                      `json:"dateModified,omitempty"`
	Document        *KnowledgeDocumentReference `json:"document,omitempty"`
	DocumentVersion *AddressableEntityRef       `json:"documentVersion,omitempty"`
	Id              string                      `json:"id,omitempty"`
	Name            string                      `json:"name,omitempty"`
	Priority        int                         `json:"priority,omitempty"`
	SelfUri         string                      `json:"selfUri,omitempty"`
}

type DocumentVariationResponseListing struct {
	Entities    []*DocumentVariationResponse `json:"entities,omitempty"`
	NextUri     string                       `json:"nextUri,omitempty"`
	PreviousUri string                       `json:"previousUri,omitempty"`
	SelfUri     string                       `json:"selfUri,omitempty"`
}

type DocumentVariationSearchChunkBlock struct {
	Confidence float32 `json:"confidence,omitempty"`
	Id         string  `json:"id,omitempty"`
	Text       string  `json:"text,omitempty"`
}

type Entity struct {
	Id string `json:"id,omitempty"`
}

type EntityReference struct {
	Id string `json:"id,omitempty"`
}

type ErrorBody struct {
	Code              string         `json:"code,omitempty"`
	ContextId         string         `json:"contextId,omitempty"`
	Details           []*Detail      `json:"details,omitempty"`
	EntityId          string         `json:"entityId,omitempty"`
	EntityName        string         `json:"entityName,omitempty"`
	Errors            []*ErrorBody   `json:"errors,omitempty"`
	Limit             *Limit         `json:"limit,omitempty"`
	Message           string         `json:"message,omitempty"`
	MessageParams     map[string]any `json:"messageParams,omitempty"`
	MessageWithParams string         `json:"messageWithParams,omitempty"`
	Status            int            `json:"status,omitempty"`
}

type FabricTag struct {
	Name string `json:"name,omitempty"`
}

type GetUploadSourceUrlJobStatusResponse struct {
	ErrorInformation *ErrorBody `json:"errorInformation,omitempty"`
	Id               string     `json:"id,omitempty"`
	SelfUri          string     `json:"selfUri,omitempty"`
	Status           string     `json:"status,omitempty"`
	UploadKey        string     `json:"uploadKey,omitempty"`
}

type GuestCategoryReference struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type GuestCategoryResponseListing struct {
	Entities    []*GuestResponseCategory `json:"entities,omitempty"`
	NextUri     string                   `json:"nextUri,omitempty"`
	PreviousUri string                   `json:"previousUri,omitempty"`
	SelfUri     string                   `json:"selfUri,omitempty"`
	SessionId   string                   `json:"sessionId,omitempty"`
}

type GuestResponseCategory struct {
	DateCreated    string                  `json:"dateCreated,omitempty"`
	DateModified   string                  `json:"dateModified,omitempty"`
	Description    string                  `json:"description,omitempty"`
	ExternalId     string                  `json:"externalId,omitempty"`
	Id             string                  `json:"id,omitempty"`
	Name           string                  `json:"name,omitempty"`
	ParentCategory *GuestCategoryReference `json:"parentCategory,omitempty"`
	SelfUri        string                  `json:"selfUri,omitempty"`
}

type ImportStatusRequest struct {
	Status string `json:"status,omitempty"`
}

type KnowledgeAnswerDocumentResponse struct {
	Answer    string                   `json:"answer,omitempty"`
	Id        string                   `json:"id,omitempty"`
	Title     string                   `json:"title,omitempty"`
	Variation *DocumentVariationAnswer `json:"variation,omitempty"`
}

type KnowledgeAnswerDocumentsResponse struct {
	AnswerGeneration *KnowledgeAnswerGenerationResponse `json:"answerGeneration,omitempty"`
	Results          []*KnowledgeAnswerDocumentResponse `json:"results,omitempty"`
}

type KnowledgeAnswerGenerationResponse struct {
	Answer    string                      `json:"answer,omitempty"`
	Documents []*AnswerGenerationDocument `json:"documents,omitempty"`
}

type KnowledgeBase struct {
	ArticleCount             int    `json:"articleCount,omitempty"`
	ContentSearchEnabled     bool   `json:"contentSearchEnabled,omitempty"`
	CoreLanguage             string `json:"coreLanguage,omitempty"`
	DateCreated              string `json:"dateCreated,omitempty"`
	DateDocumentLastModified string `json:"dateDocumentLastModified,omitempty"`
	DateModified             string `json:"dateModified,omitempty"`
	Description              string `json:"description,omitempty"`
	FaqCount                 int    `json:"faqCount,omitempty"`
	Id                       string `json:"id,omitempty"`
	Name                     string `json:"name,omitempty"`
	Published                bool   `json:"published,omitempty"`
	SelfUri                  string `json:"selfUri,omitempty"`
}

type KnowledgeBaseCreateRequest struct {
	ContentSearchEnabled bool   `json:"contentSearchEnabled,omitempty"`
	CoreLanguage         string `json:"coreLanguage,omitempty"`
	Description          string `json:"description,omitempty"`
	Name                 string `json:"name,omitempty"`
}

type KnowledgeBaseListing struct {
	Entities    []*KnowledgeBase `json:"entities,omitempty"`
	NextUri     string           `json:"nextUri,omitempty"`
	PreviousUri string           `json:"previousUri,omitempty"`
	SelfUri     string           `json:"selfUri,omitempty"`
}

type KnowledgeBaseReference struct {
	ContentSearchEnabled bool   `json:"contentSearchEnabled,omitempty"`
	Id                   string `json:"id,omitempty"`
	LanguageCode         string `json:"languageCode,omitempty"`
	SelfUri              string `json:"selfUri,omitempty"`
}

type KnowledgeBaseUpdateRequest struct {
	Description string `json:"description,omitempty"`
	Name        string `json:"name,omitempty"`
}

type KnowledgeContextReference struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type KnowledgeContextValueReference struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type KnowledgeConversationContext struct {
	ConversationId    string `json:"conversationId,omitempty"`
	ExternalContactId string `json:"externalContactId,omitempty"`
	MediaType         string `json:"mediaType,omitempty"`
	MessageType       string `json:"messageType,omitempty"`
	QueueId           string `json:"queueId,omitempty"`
}

type KnowledgeConversationContextResponse struct {
	Conversation    *AddressableEntityRef `json:"conversation,omitempty"`
	ExternalContact *AddressableEntityRef `json:"externalContact,omitempty"`
	MediaType       string                `json:"mediaType,omitempty"`
	Queue           *AddressableEntityRef `json:"queue,omitempty"`
}

type KnowledgeConversationTurn struct {
	Participant string `json:"participant,omitempty"`
	Text        string `json:"text,omitempty"`
}

type KnowledgeDocumentAlternative struct {
	Autocomplete bool   `json:"autocomplete,omitempty"`
	Phrase       string `json:"phrase,omitempty"`
}

type KnowledgeDocumentBulkRemoveRequest struct {
	Entities []*WritableEntity `json:"entities,omitempty"`
}

type KnowledgeDocumentBulkUpdateEntity struct {
	CategoryId string   `json:"categoryId,omitempty"`
	Id         string   `json:"id,omitempty"`
	LabelIds   []string `json:"labelIds,omitempty"`
}

type KnowledgeDocumentBulkUpdateRequest struct {
	Entities []*KnowledgeDocumentBulkUpdateEntity `json:"entities,omitempty"`
}

type KnowledgeDocumentBulkVersionAddEntity struct {
	Id                   string `json:"id,omitempty"`
	RestoreFromVersionId string `json:"restoreFromVersionId,omitempty"`
	RestorePrevious      bool   `json:"restorePrevious,omitempty"`
}

type KnowledgeDocumentBulkVersionAddRequest struct {
	Entities []*KnowledgeDocumentBulkVersionAddEntity `json:"entities,omitempty"`
}

type KnowledgeDocumentChunkRequest struct {
	Application           *KnowledgeSearchClientApplication `json:"application,omitempty"`
	ConfidenceThreshold   float32                           `json:"confidenceThreshold,omitempty"`
	ConversationContext   *KnowledgeConversationContext     `json:"conversationContext,omitempty"`
	Filter                *DocumentQuery                    `json:"filter,omitempty"`
	IncludeDraftDocuments bool                              `json:"includeDraftDocuments,omitempty"`
	PageNumber            int                               `json:"pageNumber,omitempty"`
	PageSize              int                               `json:"pageSize,omitempty"`
	PreprocessQuery       bool                              `json:"preprocessQuery,omitempty"`
	Query                 string                            `json:"query,omitempty"`
	QueryType             string                            `json:"queryType,omitempty"`
}

type KnowledgeDocumentChunkResponse struct {
	Application         *KnowledgeSearchClientApplication     `json:"application,omitempty"`
	ConfidenceThreshold float32                               `json:"confidenceThreshold,omitempty"`
	ConversationContext *KnowledgeConversationContextResponse `json:"conversationContext,omitempty"`
	PageCount           int                                   `json:"pageCount,omitempty"`
	PageNumber          int                                   `json:"pageNumber,omitempty"`
	PageSize            int                                   `json:"pageSize,omitempty"`
	PreprocessQuery     bool                                  `json:"preprocessQuery,omitempty"`
	Query               string                                `json:"query,omitempty"`
	QueryType           string                                `json:"queryType,omitempty"`
	Results             []*DocumentChunkBlock                 `json:"results,omitempty"`
	SearchId            string                                `json:"searchId,omitempty"`
	Total               int                                   `json:"total,omitempty"`
}

type KnowledgeDocumentCopy struct {
	Application         *KnowledgeSearchClientApplication `json:"application,omitempty"`
	ConversationContext *KnowledgeConversationContext     `json:"conversationContext,omitempty"`
	DocumentVariationId string                            `json:"documentVariationId,omitempty"`
	DocumentVersionId   string                            `json:"documentVersionId,omitempty"`
	QueryType           string                            `json:"queryType,omitempty"`
	SearchId            string                            `json:"searchId,omitempty"`
	SessionId           string                            `json:"sessionId,omitempty"`
	SurfacingMethod     string                            `json:"surfacingMethod,omitempty"`
}

type KnowledgeDocumentFeedback struct {
	Application         *KnowledgeSearchClientApplication  `json:"application,omitempty"`
	Comment             string                             `json:"comment,omitempty"`
	ConversationContext *KnowledgeConversationContext      `json:"conversationContext,omitempty"`
	DateCreated         string                             `json:"dateCreated,omitempty"`
	Document            *KnowledgeDocumentVersionReference `json:"document,omitempty"`
	DocumentVariation   *EntityReference                   `json:"documentVariation,omitempty"`
	Id                  string                             `json:"id,omitempty"`
	QueryType           string                             `json:"queryType,omitempty"`
	Rating              string                             `json:"rating,omitempty"`
	Reason              string                             `json:"reason,omitempty"`
	Search              *EntityReference                   `json:"search,omitempty"`
	SelfUri             string                             `json:"selfUri,omitempty"`
	SessionId           string                             `json:"sessionId,omitempty"`
	State               string                             `json:"state,omitempty"`
	SurfacingMethod     string                             `json:"surfacingMethod,omitempty"`
	UserId              string                             `json:"userId,omitempty"`
}

type KnowledgeDocumentFeedbackResponse struct {
	Application         *KnowledgeSearchClientApplication     `json:"application,omitempty"`
	Comment             string                                `json:"comment,omitempty"`
	ConversationContext *KnowledgeConversationContextResponse `json:"conversationContext,omitempty"`
	DateCreated         string                                `json:"dateCreated,omitempty"`
	Document            *KnowledgeDocumentVersionReference    `json:"document,omitempty"`
	DocumentVariation   *EntityReference                      `json:"documentVariation,omitempty"`
	Id                  string                                `json:"id,omitempty"`
	QueryType           string                                `json:"queryType,omitempty"`
	Rating              string                                `json:"rating,omitempty"`
	Reason              string                                `json:"reason,omitempty"`
	Search              *EntityReference                      `json:"search,omitempty"`
	SelfUri             string                                `json:"selfUri,omitempty"`
	SessionId           string                                `json:"sessionId,omitempty"`
	State               string                                `json:"state,omitempty"`
	SurfacingMethod     string                                `json:"surfacingMethod,omitempty"`
	User                *AddressableEntityRef                 `json:"user,omitempty"`
}

type KnowledgeDocumentFeedbackResponseListing struct {
	Entities    []*KnowledgeDocumentFeedbackResponse `json:"entities,omitempty"`
	NextUri     string                               `json:"nextUri,omitempty"`
	PreviousUri string                               `json:"previousUri,omitempty"`
	SelfUri     string                               `json:"selfUri,omitempty"`
}

type KnowledgeDocumentFeedbackUpdateRequest struct {
	Comment string `json:"comment,omitempty"`
	Rating  string `json:"rating,omitempty"`
	Reason  string `json:"reason,omitempty"`
	State   string `json:"state,omitempty"`
}

type KnowledgeDocumentGuestSearch struct {
	PageCount  int                                   `json:"pageCount,omitempty"`
	PageNumber int                                   `json:"pageNumber,omitempty"`
	PageSize   int                                   `json:"pageSize,omitempty"`
	Query      string                                `json:"query,omitempty"`
	QueryType  string                                `json:"queryType,omitempty"`
	Results    []*KnowledgeDocumentGuestSearchResult `json:"results,omitempty"`
	SearchId   string                                `json:"searchId,omitempty"`
	SessionId  string                                `json:"sessionId,omitempty"`
	Total      int                                   `json:"total,omitempty"`
}

type KnowledgeDocumentGuestSearchRequest struct {
	AnswerHighlightTopResults int    `json:"answerHighlightTopResults,omitempty"`
	IncludeDraftDocuments     bool   `json:"includeDraftDocuments,omitempty"`
	PageCount                 int    `json:"pageCount,omitempty"`
	PageNumber                int    `json:"pageNumber,omitempty"`
	PageSize                  int    `json:"pageSize,omitempty"`
	Query                     string `json:"query,omitempty"`
	QueryType                 string `json:"queryType,omitempty"`
	SearchId                  string `json:"searchId,omitempty"`
	SessionId                 string `json:"sessionId,omitempty"`
	Total                     int    `json:"total,omitempty"`
}

type KnowledgeDocumentGuestSearchResult struct {
	Confidence float64                               `json:"confidence,omitempty"`
	Document   *KnowledgeGuestSearchDocumentResponse `json:"document,omitempty"`
}

type KnowledgeDocumentPresentation struct {
	Application         *KnowledgeSearchClientApplication `json:"application,omitempty"`
	ConversationContext *KnowledgeConversationContext     `json:"conversationContext,omitempty"`
	Documents           []*PresentedKnowledgeDocument     `json:"documents,omitempty"`
	QueryType           string                            `json:"queryType,omitempty"`
	SearchId            string                            `json:"searchId,omitempty"`
	SessionId           string                            `json:"sessionId,omitempty"`
	SurfacingMethod     string                            `json:"surfacingMethod,omitempty"`
}

type KnowledgeDocumentQuery struct {
	Filter                *DocumentQuery         `json:"filter,omitempty"`
	IncludeDraftDocuments bool                   `json:"includeDraftDocuments,omitempty"`
	IncludeVariations     string                 `json:"includeVariations,omitempty"`
	Interval              *DocumentQueryInterval `json:"interval,omitempty"`
	PageNumber            int                    `json:"pageNumber,omitempty"`
	PageSize              int                    `json:"pageSize,omitempty"`
	SortBy                string                 `json:"sortBy,omitempty"`
	SortOrder             string                 `json:"sortOrder,omitempty"`
}

type KnowledgeDocumentQueryResponse struct {
	PageCount  int                             `json:"pageCount,omitempty"`
	PageNumber int                             `json:"pageNumber,omitempty"`
	PageSize   int                             `json:"pageSize,omitempty"`
	Results    []*KnowledgeDocumentQueryResult `json:"results,omitempty"`
	Total      int64                           `json:"total,omitempty"`
}

type KnowledgeDocumentQueryResult struct {
	Alternatives               []*KnowledgeDocumentAlternative    `json:"alternatives,omitempty"`
	Category                   *CategoryResponse                  `json:"category,omitempty"`
	CreatedBy                  *UserReference                     `json:"createdBy,omitempty"`
	DateCreated                string                             `json:"dateCreated,omitempty"`
	DateImported               string                             `json:"dateImported,omitempty"`
	DateModified               string                             `json:"dateModified,omitempty"`
	DatePublished              string                             `json:"datePublished,omitempty"`
	DocumentVersion            *AddressableEntityRef              `json:"documentVersion,omitempty"`
	ExternalId                 string                             `json:"externalId,omitempty"`
	ExternalUrl                string                             `json:"externalUrl,omitempty"`
	Id                         string                             `json:"id,omitempty"`
	KnowledgeBase              *KnowledgeBaseReference            `json:"knowledgeBase,omitempty"`
	Labels                     []*LabelResponse                   `json:"labels,omitempty"`
	LastPublishedVersionNumber int                                `json:"lastPublishedVersionNumber,omitempty"`
	ModifiedBy                 *UserReference                     `json:"modifiedBy,omitempty"`
	Readonly                   bool                               `json:"readonly,omitempty"`
	SelfUri                    string                             `json:"selfUri,omitempty"`
	Source                     *AddressableEntityRef              `json:"source,omitempty"`
	State                      string                             `json:"state,omitempty"`
	Title                      string                             `json:"title,omitempty"`
	Variations                 []*KnowledgeDocumentQueryVariation `json:"variations,omitempty"`
	Visible                    bool                               `json:"visible,omitempty"`
}

type KnowledgeDocumentQueryVariation struct {
	Body            *DocumentBody                       `json:"body,omitempty"`
	Chunks          []*DocumentVariationQueryChunkBlock `json:"chunks,omitempty"`
	Contexts        []*DocumentVariationContext         `json:"contexts,omitempty"`
	DateCreated     string                              `json:"dateCreated,omitempty"`
	DateModified    string                              `json:"dateModified,omitempty"`
	Document        *KnowledgeDocumentReference         `json:"document,omitempty"`
	DocumentVersion *AddressableEntityRef               `json:"documentVersion,omitempty"`
	Id              string                              `json:"id,omitempty"`
	Name            string                              `json:"name,omitempty"`
	Priority        int                                 `json:"priority,omitempty"`
	SelfUri         string                              `json:"selfUri,omitempty"`
}

type KnowledgeDocumentReference struct {
	Id            string                  `json:"id,omitempty"`
	KnowledgeBase *KnowledgeBaseReference `json:"knowledgeBase,omitempty"`
	SelfUri       string                  `json:"selfUri,omitempty"`
}

type KnowledgeDocumentReq struct {
	Alternatives []*KnowledgeDocumentAlternative `json:"alternatives,omitempty"`
	CategoryId   string                          `json:"categoryId,omitempty"`
	ExternalId   string                          `json:"externalId,omitempty"`
	ExternalUrl  string                          `json:"externalUrl,omitempty"`
	Id           string                          `json:"id,omitempty"`
	LabelIds     []string                        `json:"labelIds,omitempty"`
	SelfUri      string                          `json:"selfUri,omitempty"`
	Title        string                          `json:"title,omitempty"`
	Visible      bool                            `json:"visible,omitempty"`
}

type KnowledgeDocumentResponse struct {
	Alternatives               []*KnowledgeDocumentAlternative `json:"alternatives,omitempty"`
	Category                   *CategoryResponse               `json:"category,omitempty"`
	CreatedBy                  *UserReference                  `json:"createdBy,omitempty"`
	DateCreated                string                          `json:"dateCreated,omitempty"`
	DateImported               string                          `json:"dateImported,omitempty"`
	DateModified               string                          `json:"dateModified,omitempty"`
	DatePublished              string                          `json:"datePublished,omitempty"`
	DocumentVersion            *AddressableEntityRef           `json:"documentVersion,omitempty"`
	ExternalId                 string                          `json:"externalId,omitempty"`
	ExternalUrl                string                          `json:"externalUrl,omitempty"`
	Id                         string                          `json:"id,omitempty"`
	KnowledgeBase              *KnowledgeBaseReference         `json:"knowledgeBase,omitempty"`
	Labels                     []*LabelResponse                `json:"labels,omitempty"`
	LastPublishedVersionNumber int                             `json:"lastPublishedVersionNumber,omitempty"`
	ModifiedBy                 *UserReference                  `json:"modifiedBy,omitempty"`
	Readonly                   bool                            `json:"readonly,omitempty"`
	SelfUri                    string                          `json:"selfUri,omitempty"`
	Source                     *AddressableEntityRef           `json:"source,omitempty"`
	State                      string                          `json:"state,omitempty"`
	Title                      string                          `json:"title,omitempty"`
	Variations                 []*DocumentVariationResponse    `json:"variations,omitempty"`
	Visible                    bool                            `json:"visible,omitempty"`
}

type KnowledgeDocumentResponseListing struct {
	Entities    []*KnowledgeDocumentResponse `json:"entities,omitempty"`
	NextUri     string                       `json:"nextUri,omitempty"`
	PreviousUri string                       `json:"previousUri,omitempty"`
	SelfUri     string                       `json:"selfUri,omitempty"`
}

type KnowledgeDocumentSearch struct {
	AnswerGeneration    *KnowledgeAnswerGenerationResponse    `json:"answerGeneration,omitempty"`
	Application         *KnowledgeSearchClientApplication     `json:"application,omitempty"`
	ConfidenceThreshold float32                               `json:"confidenceThreshold,omitempty"`
	ConversationContext *KnowledgeConversationContextResponse `json:"conversationContext,omitempty"`
	PageCount           int                                   `json:"pageCount,omitempty"`
	PageNumber          int                                   `json:"pageNumber,omitempty"`
	PageSize            int                                   `json:"pageSize,omitempty"`
	PreprocessQuery     bool                                  `json:"preprocessQuery,omitempty"`
	Query               string                                `json:"query,omitempty"`
	QueryType           string                                `json:"queryType,omitempty"`
	Results             []*KnowledgeDocumentSearchResult      `json:"results,omitempty"`
	SearchId            string                                `json:"searchId,omitempty"`
	Total               int                                   `json:"total,omitempty"`
}

type KnowledgeDocumentSearchRequest struct {
	AnswerHighlightTopResults int                               `json:"answerHighlightTopResults,omitempty"`
	AnswerMode                []string                          `json:"answerMode,omitempty"`
	Application               *KnowledgeSearchClientApplication `json:"application,omitempty"`
	ConfidenceThreshold       float32                           `json:"confidenceThreshold,omitempty"`
	ConversationContext       *KnowledgeConversationContext     `json:"conversationContext,omitempty"`
	Filter                    *DocumentQuery                    `json:"filter,omitempty"`
	IncludeDraftDocuments     bool                              `json:"includeDraftDocuments,omitempty"`
	Interval                  *DocumentQueryInterval            `json:"interval,omitempty"`
	PageCount                 int                               `json:"pageCount,omitempty"`
	PageNumber                int                               `json:"pageNumber,omitempty"`
	PageSize                  int                               `json:"pageSize,omitempty"`
	PreprocessQuery           bool                              `json:"preprocessQuery,omitempty"`
	Query                     string                            `json:"query,omitempty"`
	QueryType                 string                            `json:"queryType,omitempty"`
	SearchId                  string                            `json:"searchId,omitempty"`
	SortBy                    string                            `json:"sortBy,omitempty"`
	SortOrder                 string                            `json:"sortOrder,omitempty"`
	Total                     int                               `json:"total,omitempty"`
}

type KnowledgeDocumentSearchResult struct {
	Confidence float64                          `json:"confidence,omitempty"`
	Document   *KnowledgeSearchDocumentResponse `json:"document,omitempty"`
}

type KnowledgeDocumentSearchVariation struct {
	Body            *DocumentBodyWithHighlight           `json:"body,omitempty"`
	Chunks          []*DocumentVariationSearchChunkBlock `json:"chunks,omitempty"`
	Contexts        []*DocumentVariationContext          `json:"contexts,omitempty"`
	DateCreated     string                               `json:"dateCreated,omitempty"`
	DateModified    string                               `json:"dateModified,omitempty"`
	Document        *KnowledgeDocumentReference          `json:"document,omitempty"`
	DocumentVersion *AddressableEntityRef                `json:"documentVersion,omitempty"`
	Id              string                               `json:"id,omitempty"`
	Name            string                               `json:"name,omitempty"`
	Priority        int                                  `json:"priority,omitempty"`
	SelfUri         string                               `json:"selfUri,omitempty"`
}

type KnowledgeDocumentSuggestion struct {
	PageSize int                                  `json:"pageSize,omitempty"`
	Query    string                               `json:"query,omitempty"`
	Results  []*KnowledgeDocumentSuggestionResult `json:"results,omitempty"`
}

type KnowledgeDocumentSuggestionRequest struct {
	Filter                *DocumentQuery         `json:"filter,omitempty"`
	IncludeDraftDocuments bool                   `json:"includeDraftDocuments,omitempty"`
	Interval              *DocumentQueryInterval `json:"interval,omitempty"`
	PageSize              int                    `json:"pageSize,omitempty"`
	Query                 string                 `json:"query,omitempty"`
}

type KnowledgeDocumentSuggestionResult struct {
	Document      *KnowledgeDocumentSuggestionResultDocument `json:"document,omitempty"`
	MatchedPhrase string                                     `json:"matchedPhrase,omitempty"`
}

type KnowledgeDocumentSuggestionResultDocument struct {
	Id            string                  `json:"id,omitempty"`
	KnowledgeBase *KnowledgeBaseReference `json:"knowledgeBase,omitempty"`
	SelfUri       string                  `json:"selfUri,omitempty"`
	Title         string                  `json:"title,omitempty"`
}

type KnowledgeDocumentVersion struct {
	DateExpires          string                     `json:"dateExpires,omitempty"`
	DatePublished        string                     `json:"datePublished,omitempty"`
	Document             *KnowledgeDocumentResponse `json:"document,omitempty"`
	Id                   string                     `json:"id,omitempty"`
	RestoreFromVersionId string                     `json:"restoreFromVersionId,omitempty"`
	SelfUri              string                     `json:"selfUri,omitempty"`
	VersionNumber        int                        `json:"versionNumber,omitempty"`
}

type KnowledgeDocumentVersionListing struct {
	Entities    []*KnowledgeDocumentVersion `json:"entities,omitempty"`
	NextUri     string                      `json:"nextUri,omitempty"`
	PreviousUri string                      `json:"previousUri,omitempty"`
	SelfUri     string                      `json:"selfUri,omitempty"`
}

type KnowledgeDocumentVersionReference struct {
	Id            string                  `json:"id,omitempty"`
	KnowledgeBase *KnowledgeBaseReference `json:"knowledgeBase,omitempty"`
	SelfUri       string                  `json:"selfUri,omitempty"`
	VersionId     string                  `json:"versionId,omitempty"`
}

type KnowledgeDocumentVersionVariation struct {
	Body            *DocumentBody               `json:"body,omitempty"`
	Contexts        []*DocumentVariationContext `json:"contexts,omitempty"`
	DateCreated     string                      `json:"dateCreated,omitempty"`
	DateModified    string                      `json:"dateModified,omitempty"`
	DocumentVersion *AddressableEntityRef       `json:"documentVersion,omitempty"`
	Id              string                      `json:"id,omitempty"`
	Name            string                      `json:"name,omitempty"`
	Priority        int                         `json:"priority,omitempty"`
	SelfUri         string                      `json:"selfUri,omitempty"`
}

type KnowledgeDocumentVersionVariationListing struct {
	Entities    []*KnowledgeDocumentVersionVariation `json:"entities,omitempty"`
	NextUri     string                               `json:"nextUri,omitempty"`
	PreviousUri string                               `json:"previousUri,omitempty"`
	SelfUri     string                               `json:"selfUri,omitempty"`
}

type KnowledgeDocumentView struct {
	Application         *KnowledgeSearchClientApplication `json:"application,omitempty"`
	ConversationContext *KnowledgeConversationContext     `json:"conversationContext,omitempty"`
	DocumentVariationId string                            `json:"documentVariationId,omitempty"`
	DocumentVersionId   string                            `json:"documentVersionId,omitempty"`
	QueryType           string                            `json:"queryType,omitempty"`
	SearchId            string                            `json:"searchId,omitempty"`
	SessionId           string                            `json:"sessionId,omitempty"`
	SurfacingMethod     string                            `json:"surfacingMethod,omitempty"`
}

type KnowledgeDocumentsAnswerFilter struct {
	AnswerMode                          []string `json:"answerMode,omitempty"`
	AppType                             string   `json:"appType,omitempty"`
	InsertHighlightIntoVariationContent bool     `json:"insertHighlightIntoVariationContent,omitempty"`
	Language                            string   `json:"language,omitempty"`
	Query                               string   `json:"query,omitempty"`
	QueryType                           string   `json:"queryType,omitempty"`
	SearchId                            string   `json:"searchId,omitempty"`
	VariationIds                        []string `json:"variationIds,omitempty"`
}

type KnowledgeExportJobDocumentsFilter struct {
	Entities []*Entity `json:"entities,omitempty"`
	Interval string    `json:"interval,omitempty"`
	SourceId string    `json:"sourceId,omitempty"`
}

type KnowledgeExportJobFilter struct {
	DocumentsFilter *KnowledgeExportJobDocumentsFilter `json:"documentsFilter,omitempty"`
	Exclude         []string                           `json:"exclude,omitempty"`
	VersionFilter   string                             `json:"versionFilter,omitempty"`
}

type KnowledgeExportJobRequest struct {
	ExportFilter    *KnowledgeExportJobFilter `json:"exportFilter,omitempty"`
	FileType        string                    `json:"fileType,omitempty"`
	JsonFileVersion int                       `json:"jsonFileVersion,omitempty"`
	SourceId        string                    `json:"sourceId,omitempty"`
}

type KnowledgeExportJobResponse struct {
	CountDocumentProcessed int                       `json:"countDocumentProcessed,omitempty"`
	CreatedBy              *UserReference            `json:"createdBy,omitempty"`
	DateCreated            string                    `json:"dateCreated,omitempty"`
	DateModified           string                    `json:"dateModified,omitempty"`
	DownloadURL            string                    `json:"downloadURL,omitempty"`
	ErrorInformation       *ErrorBody                `json:"errorInformation,omitempty"`
	ExportFilter           *KnowledgeExportJobFilter `json:"exportFilter,omitempty"`
	FileType               string                    `json:"fileType,omitempty"`
	Id                     string                    `json:"id,omitempty"`
	JsonFileVersion        int                       `json:"jsonFileVersion,omitempty"`
	KnowledgeBase          *KnowledgeBase            `json:"knowledgeBase,omitempty"`
	SelfUri                string                    `json:"selfUri,omitempty"`
	Source                 *KnowledgeOperationSource `json:"source,omitempty"`
	Status                 string                    `json:"status,omitempty"`
}

type KnowledgeGenerationSetting struct {
	AnswerGeneration   bool   `json:"answerGeneration,omitempty"`
	GenerationLanguage string `json:"generationLanguage,omitempty"`
}

type KnowledgeGroupStatistics struct {
	TotalPhraseHitCount    int `json:"totalPhraseHitCount,omitempty"`
	UnlinkedPhraseCount    int `json:"unlinkedPhraseCount,omitempty"`
	UnlinkedPhraseHitCount int `json:"unlinkedPhraseHitCount,omitempty"`
}

type KnowledgeGuestAnswerDocumentResponse struct {
	Answer    string                                 `json:"answer,omitempty"`
	Id        string                                 `json:"id,omitempty"`
	Title     string                                 `json:"title,omitempty"`
	Variation *KnowledgeGuestDocumentVariationAnswer `json:"variation,omitempty"`
}

type KnowledgeGuestAnswerDocumentsResponse struct {
	Results []*KnowledgeGuestAnswerDocumentResponse `json:"results,omitempty"`
}

type KnowledgeGuestDocumentCopy struct {
	Application         *KnowledgeGuestSearchClientApplication `json:"application,omitempty"`
	DocumentVariationId string                                 `json:"documentVariationId,omitempty"`
	DocumentVersionId   string                                 `json:"documentVersionId,omitempty"`
	QueryType           string                                 `json:"queryType,omitempty"`
	SearchId            string                                 `json:"searchId,omitempty"`
	SessionId           string                                 `json:"sessionId,omitempty"`
	SurfacingMethod     string                                 `json:"surfacingMethod,omitempty"`
}

type KnowledgeGuestDocumentFeedback struct {
	Application       *KnowledgeGuestSearchClientApplication  `json:"application,omitempty"`
	Comment           string                                  `json:"comment,omitempty"`
	DateCreated       string                                  `json:"dateCreated,omitempty"`
	Document          *KnowledgeGuestDocumentVersionReference `json:"document,omitempty"`
	DocumentVariation *EntityReference                        `json:"documentVariation,omitempty"`
	Id                string                                  `json:"id,omitempty"`
	QueryType         string                                  `json:"queryType,omitempty"`
	Rating            string                                  `json:"rating,omitempty"`
	Reason            string                                  `json:"reason,omitempty"`
	Search            *EntityReference                        `json:"search,omitempty"`
	SessionId         string                                  `json:"sessionId,omitempty"`
	State             string                                  `json:"state,omitempty"`
	SurfacingMethod   string                                  `json:"surfacingMethod,omitempty"`
}

type KnowledgeGuestDocumentPresentation struct {
	Application     *KnowledgeGuestSearchClientApplication `json:"application,omitempty"`
	Documents       []*PresentedKnowledgeDocument          `json:"documents,omitempty"`
	QueryType       string                                 `json:"queryType,omitempty"`
	SearchId        string                                 `json:"searchId,omitempty"`
	SessionId       string                                 `json:"sessionId,omitempty"`
	SurfacingMethod string                                 `json:"surfacingMethod,omitempty"`
}

type KnowledgeGuestDocumentResponse struct {
	Alternatives               []*KnowledgeDocumentAlternative    `json:"alternatives,omitempty"`
	Category                   *GuestCategoryReference            `json:"category,omitempty"`
	CreatedBy                  *UserReference                     `json:"createdBy,omitempty"`
	DateCreated                string                             `json:"dateCreated,omitempty"`
	DateImported               string                             `json:"dateImported,omitempty"`
	DateModified               string                             `json:"dateModified,omitempty"`
	DatePublished              string                             `json:"datePublished,omitempty"`
	DocumentVersion            *AddressableEntityRef              `json:"documentVersion,omitempty"`
	Id                         string                             `json:"id,omitempty"`
	LastPublishedVersionNumber int                                `json:"lastPublishedVersionNumber,omitempty"`
	ModifiedBy                 *UserReference                     `json:"modifiedBy,omitempty"`
	SelfUri                    string                             `json:"selfUri,omitempty"`
	SessionId                  string                             `json:"sessionId,omitempty"`
	State                      string                             `json:"state,omitempty"`
	Title                      string                             `json:"title,omitempty"`
	Variations                 []*KnowledgeGuestDocumentVariation `json:"variations,omitempty"`
	Visible                    bool                               `json:"visible,omitempty"`
}

type KnowledgeGuestDocumentResponseListing struct {
	Entities    []*KnowledgeGuestDocumentResponse `json:"entities,omitempty"`
	NextUri     string                            `json:"nextUri,omitempty"`
	PreviousUri string                            `json:"previousUri,omitempty"`
	SelfUri     string                            `json:"selfUri,omitempty"`
}

type KnowledgeGuestDocumentSuggestion struct {
	PageSize  int                                       `json:"pageSize,omitempty"`
	Query     string                                    `json:"query,omitempty"`
	Results   []*KnowledgeGuestDocumentSuggestionResult `json:"results,omitempty"`
	SessionId string                                    `json:"sessionId,omitempty"`
}

type KnowledgeGuestDocumentSuggestionRequest struct {
	IncludeDraftDocuments bool   `json:"includeDraftDocuments,omitempty"`
	PageSize              int    `json:"pageSize,omitempty"`
	Query                 string `json:"query,omitempty"`
}

type KnowledgeGuestDocumentSuggestionResult struct {
	MatchedPhrase string `json:"matchedPhrase,omitempty"`
}

type KnowledgeGuestDocumentVariation struct {
	Body            *DocumentBody                             `json:"body,omitempty"`
	Contexts        []*KnowledgeGuestDocumentVariationContext `json:"contexts,omitempty"`
	DateCreated     string                                    `json:"dateCreated,omitempty"`
	DateModified    string                                    `json:"dateModified,omitempty"`
	Document        *AddressableEntityRef                     `json:"document,omitempty"`
	DocumentVersion *AddressableEntityRef                     `json:"documentVersion,omitempty"`
	Id              string                                    `json:"id,omitempty"`
	SelfUri         string                                    `json:"selfUri,omitempty"`
}

type KnowledgeGuestDocumentVariationAnswer struct {
	Body            *DocumentBodyWithHighlight                `json:"body,omitempty"`
	Contexts        []*KnowledgeGuestDocumentVariationContext `json:"contexts,omitempty"`
	DateCreated     string                                    `json:"dateCreated,omitempty"`
	DateModified    string                                    `json:"dateModified,omitempty"`
	Document        *AddressableEntityRef                     `json:"document,omitempty"`
	DocumentVersion *AddressableEntityRef                     `json:"documentVersion,omitempty"`
	Id              string                                    `json:"id,omitempty"`
	SelfUri         string                                    `json:"selfUri,omitempty"`
}

type KnowledgeGuestDocumentVariationContext struct {
	Context *AddressableEntityRef   `json:"context,omitempty"`
	Values  []*AddressableEntityRef `json:"values,omitempty"`
}

type KnowledgeGuestDocumentVersionReference struct {
	Id        string `json:"id,omitempty"`
	VersionId string `json:"versionId,omitempty"`
}

type KnowledgeGuestDocumentView struct {
	DocumentVariationId string `json:"documentVariationId,omitempty"`
	DocumentVersionId   string `json:"documentVersionId,omitempty"`
	QueryType           string `json:"queryType,omitempty"`
	SearchId            string `json:"searchId,omitempty"`
	SurfacingMethod     string `json:"surfacingMethod,omitempty"`
}

type KnowledgeGuestSearchClientApplication struct {
	Assistant  *EntityReference `json:"assistant,omitempty"`
	BotFlow    *EntityReference `json:"botFlow,omitempty"`
	Deployment *EntityReference `json:"deployment,omitempty"`
	Type       string           `json:"type,omitempty"`
}

type KnowledgeGuestSearchDocumentResponse struct {
	Alternatives               []*KnowledgeDocumentAlternative          `json:"alternatives,omitempty"`
	Answer                     string                                   `json:"answer,omitempty"`
	Category                   *GuestCategoryReference                  `json:"category,omitempty"`
	CreatedBy                  *UserReference                           `json:"createdBy,omitempty"`
	DateCreated                string                                   `json:"dateCreated,omitempty"`
	DateImported               string                                   `json:"dateImported,omitempty"`
	DateModified               string                                   `json:"dateModified,omitempty"`
	DatePublished              string                                   `json:"datePublished,omitempty"`
	DocumentVersion            *AddressableEntityRef                    `json:"documentVersion,omitempty"`
	Id                         string                                   `json:"id,omitempty"`
	LastPublishedVersionNumber int                                      `json:"lastPublishedVersionNumber,omitempty"`
	ModifiedBy                 *UserReference                           `json:"modifiedBy,omitempty"`
	SelfUri                    string                                   `json:"selfUri,omitempty"`
	SessionId                  string                                   `json:"sessionId,omitempty"`
	State                      string                                   `json:"state,omitempty"`
	Title                      string                                   `json:"title,omitempty"`
	Variations                 []*KnowledgeGuestDocumentVariationAnswer `json:"variations,omitempty"`
	Visible                    bool                                     `json:"visible,omitempty"`
}

type KnowledgeGuestSession struct {
	App              *KnowledgeGuestSessionApp       `json:"app,omitempty"`
	Contexts         []*KnowledgeGuestSessionContext `json:"contexts,omitempty"`
	CustomerId       string                          `json:"customerId,omitempty"`
	Id               string                          `json:"id,omitempty"`
	JourneySessionId string                          `json:"journeySessionId,omitempty"`
	PageUrl          string                          `json:"pageUrl,omitempty"`
}

type KnowledgeGuestSessionApp struct {
	DeploymentId string `json:"deploymentId,omitempty"`
	Type         string `json:"type,omitempty"`
}

type KnowledgeGuestSessionContext struct {
	Id     string    `json:"id,omitempty"`
	Values []*Entity `json:"values,omitempty"`
}

type KnowledgeImportJobError struct {
	Code              string         `json:"code,omitempty"`
	ContextId         string         `json:"contextId,omitempty"`
	Details           []*Detail      `json:"details,omitempty"`
	DocumentIndex     int            `json:"documentIndex,omitempty"`
	EntityId          string         `json:"entityId,omitempty"`
	EntityName        string         `json:"entityName,omitempty"`
	Errors            []*ErrorBody   `json:"errors,omitempty"`
	Limit             *Limit         `json:"limit,omitempty"`
	Message           string         `json:"message,omitempty"`
	MessageParams     map[string]any `json:"messageParams,omitempty"`
	MessageWithParams string         `json:"messageWithParams,omitempty"`
	Status            int            `json:"status,omitempty"`
}

type KnowledgeImportJobReport struct {
	Errors     []*KnowledgeImportJobError    `json:"errors,omitempty"`
	Statistics *KnowledgeImportJobStatistics `json:"statistics,omitempty"`
}

type KnowledgeImportJobRequest struct {
	FileType             string                      `json:"fileType,omitempty"`
	Settings             *KnowledgeImportJobSettings `json:"settings,omitempty"`
	SkipConfirmationStep bool                        `json:"skipConfirmationStep,omitempty"`
	UploadKey            string                      `json:"uploadKey,omitempty"`
}

type KnowledgeImportJobResponse struct {
	CreatedBy            *UserReference              `json:"createdBy,omitempty"`
	DateCreated          string                      `json:"dateCreated,omitempty"`
	DateModified         string                      `json:"dateModified,omitempty"`
	DownloadURL          string                      `json:"downloadURL,omitempty"`
	FailedEntitiesURL    string                      `json:"failedEntitiesURL,omitempty"`
	FileType             string                      `json:"fileType,omitempty"`
	Id                   string                      `json:"id,omitempty"`
	KnowledgeBase        *KnowledgeBase              `json:"knowledgeBase,omitempty"`
	Report               *KnowledgeImportJobReport   `json:"report,omitempty"`
	SelfUri              string                      `json:"selfUri,omitempty"`
	Settings             *KnowledgeImportJobSettings `json:"settings,omitempty"`
	SkipConfirmationStep bool                        `json:"skipConfirmationStep,omitempty"`
	Status               string                      `json:"status,omitempty"`
	UploadKey            string                      `json:"uploadKey,omitempty"`
}

type KnowledgeImportJobSettings struct {
	CategoryId  string   `json:"categoryId,omitempty"`
	ImportAsNew bool     `json:"importAsNew,omitempty"`
	LabelIds    []string `json:"labelIds,omitempty"`
	Visible     bool     `json:"visible,omitempty"`
}

type KnowledgeImportJobStatistics struct {
	CountCategoryImportFailure        int  `json:"countCategoryImportFailure,omitempty"`
	CountCategoryImportSuccess        int  `json:"countCategoryImportSuccess,omitempty"`
	CountCategoryValidationFailure    int  `json:"countCategoryValidationFailure,omitempty"`
	CountCategoryValidationSuccess    int  `json:"countCategoryValidationSuccess,omitempty"`
	CountDocumentImportActivityCreate int  `json:"countDocumentImportActivityCreate,omitempty"`
	CountDocumentImportActivityUpdate int  `json:"countDocumentImportActivityUpdate,omitempty"`
	CountDocumentImportFailure        int  `json:"countDocumentImportFailure,omitempty"`
	CountDocumentImportSuccess        int  `json:"countDocumentImportSuccess,omitempty"`
	CountDocumentStateDraft           int  `json:"countDocumentStateDraft,omitempty"`
	CountDocumentStatePublished       int  `json:"countDocumentStatePublished,omitempty"`
	CountDocumentValidationFailure    int  `json:"countDocumentValidationFailure,omitempty"`
	CountDocumentValidationSuccess    int  `json:"countDocumentValidationSuccess,omitempty"`
	CountLabelImportFailure           int  `json:"countLabelImportFailure,omitempty"`
	CountLabelImportSuccess           int  `json:"countLabelImportSuccess,omitempty"`
	CountLabelValidationFailure       int  `json:"countLabelValidationFailure,omitempty"`
	CountLabelValidationSuccess       int  `json:"countLabelValidationSuccess,omitempty"`
	MigrationDetected                 bool `json:"migrationDetected,omitempty"`
}

type KnowledgeIntegrationFilter struct {
	Action string                             `json:"action,omitempty"`
	Name   string                             `json:"name,omitempty"`
	Type   string                             `json:"type,omitempty"`
	Values []*KnowledgeIntegrationFilterValue `json:"values,omitempty"`
}

type KnowledgeIntegrationFilterValue struct {
	Key   string `json:"key,omitempty"`
	Value string `json:"value,omitempty"`
}

type KnowledgeIntegrationOptionsResponse struct {
	Filters []*KnowledgeIntegrationFilter `json:"filters,omitempty"`
}

type KnowledgeIntegrationReference struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type KnowledgeOperationSource struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
	Type    string `json:"type,omitempty"`
}

type KnowledgeParseImportResult struct {
	Errors  []*ErrorBody `json:"errors,omitempty"`
	Failure int          `json:"failure,omitempty"`
	Success int          `json:"success,omitempty"`
}

type KnowledgeParseJobRequest struct {
	Hints     []string `json:"hints,omitempty"`
	UploadKey string   `json:"uploadKey,omitempty"`
}

type KnowledgeParseJobRequestImport struct {
	Edits    []*KnowledgeParseRecord `json:"edits,omitempty"`
	Excludes []string                `json:"excludes,omitempty"`
}

type KnowledgeParseJobRequestPatch struct {
	Hints []string `json:"hints,omitempty"`
}

type KnowledgeParseJobResponse struct {
	CreatedBy    *UserReference              `json:"createdBy,omitempty"`
	DateCreated  string                      `json:"dateCreated,omitempty"`
	DateModified string                      `json:"dateModified,omitempty"`
	DownloadURL  string                      `json:"downloadURL,omitempty"`
	Hints        []string                    `json:"hints,omitempty"`
	Id           string                      `json:"id,omitempty"`
	ImportResult *KnowledgeParseImportResult `json:"importResult,omitempty"`
	ParseResults []*KnowledgeParseRecord     `json:"parseResults,omitempty"`
	SelfUri      string                      `json:"selfUri,omitempty"`
	Status       string                      `json:"status,omitempty"`
}

type KnowledgeParseRecord struct {
	Body  *DocumentBody `json:"body,omitempty"`
	Id    string        `json:"id,omitempty"`
	Title string        `json:"title,omitempty"`
}

type KnowledgeRetrievedReference struct {
	Confidence        float64 `json:"confidence,omitempty"`
	FileName          string  `json:"fileName,omitempty"`
	Text              string  `json:"text,omitempty"`
	Url               string  `json:"url,omitempty"`
	UsedForGeneration bool    `json:"usedForGeneration,omitempty"`
}

type KnowledgeSearchClientApplication struct {
	Assistant  *AddressableEntityRef `json:"assistant,omitempty"`
	BotFlow    *AddressableEntityRef `json:"botFlow,omitempty"`
	Deployment *AddressableEntityRef `json:"deployment,omitempty"`
	Type       string                `json:"type,omitempty"`
}

type KnowledgeSearchDocumentResponse struct {
	Alternatives               []*KnowledgeDocumentAlternative     `json:"alternatives,omitempty"`
	Answer                     string                              `json:"answer,omitempty"`
	Category                   *CategoryResponse                   `json:"category,omitempty"`
	CreatedBy                  *UserReference                      `json:"createdBy,omitempty"`
	DateCreated                string                              `json:"dateCreated,omitempty"`
	DateImported               string                              `json:"dateImported,omitempty"`
	DateModified               string                              `json:"dateModified,omitempty"`
	DatePublished              string                              `json:"datePublished,omitempty"`
	DocumentVersion            *AddressableEntityRef               `json:"documentVersion,omitempty"`
	ExternalId                 string                              `json:"externalId,omitempty"`
	ExternalUrl                string                              `json:"externalUrl,omitempty"`
	Id                         string                              `json:"id,omitempty"`
	KnowledgeBase              *KnowledgeBaseReference             `json:"knowledgeBase,omitempty"`
	Labels                     []*LabelResponse                    `json:"labels,omitempty"`
	LastPublishedVersionNumber int                                 `json:"lastPublishedVersionNumber,omitempty"`
	ModifiedBy                 *UserReference                      `json:"modifiedBy,omitempty"`
	Readonly                   bool                                `json:"readonly,omitempty"`
	SelfUri                    string                              `json:"selfUri,omitempty"`
	Source                     *AddressableEntityRef               `json:"source,omitempty"`
	State                      string                              `json:"state,omitempty"`
	Title                      string                              `json:"title,omitempty"`
	Variations                 []*KnowledgeDocumentSearchVariation `json:"variations,omitempty"`
	Visible                    bool                                `json:"visible,omitempty"`
}

type KnowledgeSearchPreviewRequest struct {
	Application         *V3KnowledgeSearchPreviewClientApplication `json:"application,omitempty"`
	ConversationContext *KnowledgeV3PreviewConversationContext     `json:"conversationContext,omitempty"`
	ConversationTurns   []*KnowledgeConversationTurn               `json:"conversationTurns,omitempty"`
	Filter              *V3SourceTagFilter                         `json:"filter,omitempty"`
	GenerationSetting   *KnowledgeGenerationSetting                `json:"generationSetting,omitempty"`
	Query               string                                     `json:"query,omitempty"`
	Sources             []*V3SourceRef                             `json:"sources,omitempty"`
	Stateful            bool                                       `json:"stateful,omitempty"`
}

type KnowledgeSearchPreviewResponse struct {
	Application         *V3KnowledgeSearchPreviewClientApplication `json:"application,omitempty"`
	ConversationContext *KnowledgeV3PreviewConversationContext     `json:"conversationContext,omitempty"`
	Query               string                                     `json:"query,omitempty"`
	Result              *KnowledgeSearchResult                     `json:"result,omitempty"`
	SearchId            string                                     `json:"searchId,omitempty"`
	SessionId           string                                     `json:"sessionId,omitempty"`
}

type KnowledgeSearchResult struct {
	FailureReason       string                         `json:"failureReason,omitempty"`
	GeneratedAnswer     string                         `json:"generatedAnswer,omitempty"`
	Message             string                         `json:"message,omitempty"`
	RetrievedReferences []*KnowledgeRetrievedReference `json:"retrievedReferences,omitempty"`
}

type KnowledgeSettingListing struct {
	Entities    []*KnowledgeSettingsResponse `json:"entities,omitempty"`
	NextUri     string                       `json:"nextUri,omitempty"`
	PreviousUri string                       `json:"previousUri,omitempty"`
	SelfUri     string                       `json:"selfUri,omitempty"`
}

type KnowledgeSettingsRequest struct {
	Description       string                      `json:"description,omitempty"`
	Filter            *V3SourceTagFilter          `json:"filter,omitempty"`
	GenerationSetting *KnowledgeGenerationSetting `json:"generationSetting,omitempty"`
	Name              string                      `json:"name,omitempty"`
	Sources           []*V3SourceRef              `json:"sources,omitempty"`
	Stateful          bool                        `json:"stateful,omitempty"`
}

type KnowledgeSettingsResponse struct {
	DateCreated       string                      `json:"dateCreated,omitempty"`
	DateModified      string                      `json:"dateModified,omitempty"`
	Description       string                      `json:"description,omitempty"`
	Filter            *V3SourceTagFilter          `json:"filter,omitempty"`
	GenerationSetting *KnowledgeGenerationSetting `json:"generationSetting,omitempty"`
	Id                string                      `json:"id,omitempty"`
	ModifiedBy        *UserReference              `json:"modifiedBy,omitempty"`
	Name              string                      `json:"name,omitempty"`
	SelfUri           string                      `json:"selfUri,omitempty"`
	Sources           []*V3SourceRef              `json:"sources,omitempty"`
	Stateful          bool                        `json:"stateful,omitempty"`
}

type KnowledgeSourcesSearchRequest struct {
	Application         *V3KnowledgeSearchClientApplication `json:"application,omitempty"`
	ConversationContext *KnowledgeV3ConversationContext     `json:"conversationContext,omitempty"`
	ConversationTurns   []*KnowledgeConversationTurn        `json:"conversationTurns,omitempty"`
	GenerationLanguage  string                              `json:"generationLanguage,omitempty"`
	KnowledgeSettingId  string                              `json:"knowledgeSettingId,omitempty"`
	Query               string                              `json:"query,omitempty"`
	QueryType           string                              `json:"queryType,omitempty"`
	SessionId           string                              `json:"sessionId,omitempty"`
}

type KnowledgeSourcesSearchResponse struct {
	AnswerGeneration    bool                                    `json:"answerGeneration,omitempty"`
	Application         *V3KnowledgeSearchClientApplication     `json:"application,omitempty"`
	ConversationContext *KnowledgeV3ConversationContextResponse `json:"conversationContext,omitempty"`
	GenerationLanguage  string                                  `json:"generationLanguage,omitempty"`
	KnowledgeSettingId  string                                  `json:"knowledgeSettingId,omitempty"`
	Query               string                                  `json:"query,omitempty"`
	QueryType           string                                  `json:"queryType,omitempty"`
	Result              *KnowledgeSearchResult                  `json:"result,omitempty"`
	SearchId            string                                  `json:"searchId,omitempty"`
	SessionId           string                                  `json:"sessionId,omitempty"`
}

type KnowledgeSyncJobReport struct {
	Errors     []*ErrorBody                `json:"errors,omitempty"`
	Statistics *KnowledgeSyncJobStatistics `json:"statistics,omitempty"`
}

type KnowledgeSyncJobRequest struct {
	SourceId  string `json:"sourceId,omitempty"`
	UploadKey string `json:"uploadKey,omitempty"`
}

type KnowledgeSyncJobResponse struct {
	CreatedBy         *UserReference            `json:"createdBy,omitempty"`
	DateCreated       string                    `json:"dateCreated,omitempty"`
	DateModified      string                    `json:"dateModified,omitempty"`
	DownloadURL       string                    `json:"downloadURL,omitempty"`
	FailedEntitiesURL string                    `json:"failedEntitiesURL,omitempty"`
	Id                string                    `json:"id,omitempty"`
	KnowledgeBase     *KnowledgeBaseReference   `json:"knowledgeBase,omitempty"`
	Report            *KnowledgeSyncJobReport   `json:"report,omitempty"`
	SelfUri           string                    `json:"selfUri,omitempty"`
	Source            *KnowledgeOperationSource `json:"source,omitempty"`
	Status            string                    `json:"status,omitempty"`
	UploadKey         string                    `json:"uploadKey,omitempty"`
}

type KnowledgeSyncJobStatistics struct {
	CountCategoryDeleteFailure        int `json:"countCategoryDeleteFailure,omitempty"`
	CountCategoryDeleteSuccess        int `json:"countCategoryDeleteSuccess,omitempty"`
	CountCategoryImportFailure        int `json:"countCategoryImportFailure,omitempty"`
	CountCategoryImportSuccess        int `json:"countCategoryImportSuccess,omitempty"`
	CountDocumentDeleteFailure        int `json:"countDocumentDeleteFailure,omitempty"`
	CountDocumentDeleteSuccess        int `json:"countDocumentDeleteSuccess,omitempty"`
	CountDocumentImportActivityCreate int `json:"countDocumentImportActivityCreate,omitempty"`
	CountDocumentImportActivityUpdate int `json:"countDocumentImportActivityUpdate,omitempty"`
	CountDocumentImportFailure        int `json:"countDocumentImportFailure,omitempty"`
	CountDocumentImportSuccess        int `json:"countDocumentImportSuccess,omitempty"`
	CountDocumentStateDraft           int `json:"countDocumentStateDraft,omitempty"`
	CountDocumentStatePublished       int `json:"countDocumentStatePublished,omitempty"`
	CountLabelDeleteFailure           int `json:"countLabelDeleteFailure,omitempty"`
	CountLabelDeleteSuccess           int `json:"countLabelDeleteSuccess,omitempty"`
	CountLabelImportFailure           int `json:"countLabelImportFailure,omitempty"`
	CountLabelImportSuccess           int `json:"countLabelImportSuccess,omitempty"`
}

type KnowledgeSyncRequest struct {
}

type KnowledgeV3ConversationContext struct {
	ConversationId    string `json:"conversationId,omitempty"`
	ExternalContactId string `json:"externalContactId,omitempty"`
	MediaType         string `json:"mediaType,omitempty"`
	MessageType       string `json:"messageType,omitempty"`
	QueueId           string `json:"queueId,omitempty"`
}

type KnowledgeV3ConversationContextResponse struct {
	Conversation    *AddressableEntityRef `json:"conversation,omitempty"`
	ExternalContact *AddressableEntityRef `json:"externalContact,omitempty"`
	MediaType       string                `json:"mediaType,omitempty"`
	Queue           *AddressableEntityRef `json:"queue,omitempty"`
}

type KnowledgeV3PreviewConversationContext struct {
	MediaType string `json:"mediaType,omitempty"`
}

type LabelCreateRequest struct {
	Color      string `json:"color,omitempty"`
	ExternalId string `json:"externalId,omitempty"`
	Id         string `json:"id,omitempty"`
	Name       string `json:"name,omitempty"`
	SelfUri    string `json:"selfUri,omitempty"`
}

type LabelListing struct {
	Entities    []*LabelResponse `json:"entities,omitempty"`
	NextUri     string           `json:"nextUri,omitempty"`
	PreviousUri string           `json:"previousUri,omitempty"`
	SelfUri     string           `json:"selfUri,omitempty"`
}

type LabelResponse struct {
	Color         string `json:"color,omitempty"`
	DateCreated   string `json:"dateCreated,omitempty"`
	DateModified  string `json:"dateModified,omitempty"`
	DocumentCount int    `json:"documentCount,omitempty"`
	ExternalId    string `json:"externalId,omitempty"`
	Id            string `json:"id,omitempty"`
	Name          string `json:"name,omitempty"`
	SelfUri       string `json:"selfUri,omitempty"`
}

type LabelUpdateRequest struct {
	Color      string `json:"color,omitempty"`
	ExternalId string `json:"externalId,omitempty"`
	Id         string `json:"id,omitempty"`
	Name       string `json:"name,omitempty"`
	SelfUri    string `json:"selfUri,omitempty"`
}

type Limit struct {
	Key       string `json:"key,omitempty"`
	Namespace string `json:"namespace,omitempty"`
	Value     int64  `json:"value,omitempty"`
}

type OperationCreatorUserResponse struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
	Type    string `json:"type,omitempty"`
}

type OperationListing struct {
	Entities    []*OperationResponse `json:"entities,omitempty"`
	NextUri     string               `json:"nextUri,omitempty"`
	PreviousUri string               `json:"previousUri,omitempty"`
	SelfUri     string               `json:"selfUri,omitempty"`
}

type OperationResponse struct {
	CreatedBy    *UserReference            `json:"createdBy,omitempty"`
	DateCreated  string                    `json:"dateCreated,omitempty"`
	DateModified string                    `json:"dateModified,omitempty"`
	Id           string                    `json:"id,omitempty"`
	SelfUri      string                    `json:"selfUri,omitempty"`
	Source       *KnowledgeOperationSource `json:"source,omitempty"`
	Status       string                    `json:"status,omitempty"`
	Type         string                    `json:"type,omitempty"`
}

type OrgV3SourcesTagsResponse struct {
	Entities   []*V3SourceTagResponse `json:"entities,omitempty"`
	PageCount  int                    `json:"pageCount,omitempty"`
	PageNumber int                    `json:"pageNumber,omitempty"`
	PageSize   int                    `json:"pageSize,omitempty"`
	Total      int64                  `json:"total,omitempty"`
}

type PhraseAssociations struct {
	DocumentId string `json:"documentId,omitempty"`
	PhraseId   string `json:"phraseId,omitempty"`
}

type PresentedKnowledgeDocument struct {
	DocumentId          string `json:"documentId,omitempty"`
	DocumentVariationId string `json:"documentVariationId,omitempty"`
	DocumentVersionId   string `json:"documentVersionId,omitempty"`
	SurfacingMethod     string `json:"surfacingMethod,omitempty"`
}

type SalesforceSettings struct {
	BaseUrl    string   `json:"baseUrl,omitempty"`
	Categories []string `json:"categories,omitempty"`
	Channel    string   `json:"channel,omitempty"`
	Language   string   `json:"language,omitempty"`
}

type SalesforceSourceRequest struct {
	Id             string              `json:"id,omitempty"`
	IntegrationId  string              `json:"integrationId,omitempty"`
	Name           string              `json:"name,omitempty"`
	SchedulePeriod int                 `json:"schedulePeriod,omitempty"`
	SelfUri        string              `json:"selfUri,omitempty"`
	Settings       *SalesforceSettings `json:"settings,omitempty"`
}

type SalesforceSourceResponse struct {
	DateCreated    string                         `json:"dateCreated,omitempty"`
	DateModified   string                         `json:"dateModified,omitempty"`
	Id             string                         `json:"id,omitempty"`
	Integration    *KnowledgeIntegrationReference `json:"integration,omitempty"`
	LastSync       *SourceLastSync                `json:"lastSync,omitempty"`
	Name           string                         `json:"name,omitempty"`
	SchedulePeriod int                            `json:"schedulePeriod,omitempty"`
	SelfUri        string                         `json:"selfUri,omitempty"`
	Settings       *SalesforceSettings            `json:"settings,omitempty"`
	Type           string                         `json:"type,omitempty"`
}

type SearchUpdateRequest struct {
	Answered        bool              `json:"answered,omitempty"`
	SelectedAnswer  *SelectedAnswer   `json:"selectedAnswer,omitempty"`
	SelectedAnswers []*SelectedAnswer `json:"selectedAnswers,omitempty"`
	SessionId       string            `json:"sessionId,omitempty"`
}

type SelectedAnswer struct {
	Document *AddressableEntityRef `json:"document,omitempty"`
}

type ServiceNowSettings struct {
	BaseUrl          string   `json:"baseUrl,omitempty"`
	Categories       []string `json:"categories,omitempty"`
	KnowledgeBaseIds []string `json:"knowledgeBaseIds,omitempty"`
	Language         string   `json:"language,omitempty"`
}

type ServiceNowSourceRequest struct {
	Id             string              `json:"id,omitempty"`
	IntegrationId  string              `json:"integrationId,omitempty"`
	Name           string              `json:"name,omitempty"`
	SchedulePeriod int                 `json:"schedulePeriod,omitempty"`
	SelfUri        string              `json:"selfUri,omitempty"`
	Settings       *ServiceNowSettings `json:"settings,omitempty"`
}

type ServiceNowSourceResponse struct {
	DateCreated    string                         `json:"dateCreated,omitempty"`
	DateModified   string                         `json:"dateModified,omitempty"`
	Id             string                         `json:"id,omitempty"`
	Integration    *KnowledgeIntegrationReference `json:"integration,omitempty"`
	LastSync       *SourceLastSync                `json:"lastSync,omitempty"`
	Name           string                         `json:"name,omitempty"`
	SchedulePeriod int                            `json:"schedulePeriod,omitempty"`
	SelfUri        string                         `json:"selfUri,omitempty"`
	Settings       *ServiceNowSettings            `json:"settings,omitempty"`
	Type           string                         `json:"type,omitempty"`
}

type SharepointAuthenticationProperties struct {
	AuthenticationUrl string `json:"authenticationUrl,omitempty"`
	ClientId          string `json:"clientId,omitempty"`
	RedirectUrl       string `json:"redirectUrl,omitempty"`
	TenantId          string `json:"tenantId,omitempty"`
}

type SourceBaseResponse struct {
	DateCreated    string                         `json:"dateCreated,omitempty"`
	DateModified   string                         `json:"dateModified,omitempty"`
	Id             string                         `json:"id,omitempty"`
	Integration    *KnowledgeIntegrationReference `json:"integration,omitempty"`
	LastSync       *SourceLastSync                `json:"lastSync,omitempty"`
	Name           string                         `json:"name,omitempty"`
	SchedulePeriod int                            `json:"schedulePeriod,omitempty"`
	SelfUri        string                         `json:"selfUri,omitempty"`
	Type           string                         `json:"type,omitempty"`
}

type SourceLastSync struct {
	DateEnded   string     `json:"dateEnded,omitempty"`
	DateStarted string     `json:"dateStarted,omitempty"`
	Error       *ErrorBody `json:"error,omitempty"`
	State       string     `json:"state,omitempty"`
}

type SourceSyncResponse struct {
	DateCreated   string                `json:"dateCreated,omitempty"`
	DateModified  string                `json:"dateModified,omitempty"`
	Error         *ErrorBody            `json:"error,omitempty"`
	KnowledgeBase *AddressableEntityRef `json:"knowledgeBase,omitempty"`
	Source        *AddressableEntityRef `json:"source,omitempty"`
	State         string                `json:"state,omitempty"`
}

type SyncStatusRequest struct {
	Status string `json:"status,omitempty"`
}

type UnansweredGroup struct {
	Id                 string                              `json:"id,omitempty"`
	Label              string                              `json:"label,omitempty"`
	PhraseGroups       []*UnansweredPhraseGroup            `json:"phraseGroups,omitempty"`
	SelfUri            string                              `json:"selfUri,omitempty"`
	Statistics         *KnowledgeGroupStatistics           `json:"statistics,omitempty"`
	SuggestedDocuments []*UnansweredGroupSuggestedDocument `json:"suggestedDocuments,omitempty"`
}

type UnansweredGroupSuggestedDocument struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type UnansweredGroups struct {
	Entities []*UnansweredGroup `json:"entities,omitempty"`
}

type UnansweredPhrase struct {
	Id                     string `json:"id,omitempty"`
	Text                   string `json:"text,omitempty"`
	UnlinkedPhraseHitCount int    `json:"unlinkedPhraseHitCount,omitempty"`
}

type UnansweredPhraseGroup struct {
	Id                     string              `json:"id,omitempty"`
	Label                  string              `json:"label,omitempty"`
	Phrases                []*UnansweredPhrase `json:"phrases,omitempty"`
	SelfUri                string              `json:"selfUri,omitempty"`
	UnlinkedPhraseCount    int                 `json:"unlinkedPhraseCount,omitempty"`
	UnlinkedPhraseHitCount int                 `json:"unlinkedPhraseHitCount,omitempty"`
}

type UnansweredPhraseGroupPatchRequestBody struct {
	DateEnd            string                `json:"dateEnd,omitempty"`
	DateStart          string                `json:"dateStart,omitempty"`
	PhraseAssociations []*PhraseAssociations `json:"phraseAssociations,omitempty"`
}

type UnansweredPhraseGroupUpdateResponse struct {
	Group              *UnansweredGroup      `json:"group,omitempty"`
	PhraseAssociations []*PhraseAssociations `json:"phraseAssociations,omitempty"`
}

type UploadUrlRequest struct {
	ContentMd5              string `json:"contentMd5,omitempty"`
	ContentType             string `json:"contentType,omitempty"`
	FileName                string `json:"fileName,omitempty"`
	ServerSideEncryption    string `json:"serverSideEncryption,omitempty"`
	SignedUrlTimeoutSeconds int    `json:"signedUrlTimeoutSeconds,omitempty"`
}

type UploadUrlResponse struct {
	Headers   map[string]any `json:"headers,omitempty"`
	UploadKey string         `json:"uploadKey,omitempty"`
	Url       string         `json:"url,omitempty"`
}

type UserReference struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type V3KnowledgeSearchClientApplication struct {
	Assistant *AddressableEntityRef `json:"assistant,omitempty"`
	BotFlow   *AddressableEntityRef `json:"botFlow,omitempty"`
	Type      string                `json:"type,omitempty"`
}

type V3KnowledgeSearchPreviewClientApplication struct {
	Type string `json:"type,omitempty"`
}

type V3SourceCreateRequest struct {
	ConnectionId     string                    `json:"connectionId,omitempty"`
	Filters          *V3SourceFilter           `json:"filters,omitempty"`
	Name             string                    `json:"name,omitempty"`
	ScheduleSettings *V3SourceScheduleSettings `json:"scheduleSettings,omitempty"`
	TriggerType      string                    `json:"triggerType,omitempty"`
	Type             string                    `json:"type,omitempty"`
}

type V3SourceDetailedResponse struct {
	ConnectionId     string                       `json:"connectionId,omitempty"`
	CreatedBy        *UserReference               `json:"createdBy,omitempty"`
	DateCreated      string                       `json:"dateCreated,omitempty"`
	DateModified     string                       `json:"dateModified,omitempty"`
	FilterDetails    *V3SourceFilterDetails       `json:"filterDetails,omitempty"`
	Filters          *V3SourceFilter              `json:"filters,omitempty"`
	Id               string                       `json:"id,omitempty"`
	LastSync         *V3SourceLastSynchronization `json:"lastSync,omitempty"`
	ModifiedBy       *UserReference               `json:"modifiedBy,omitempty"`
	Name             string                       `json:"name,omitempty"`
	ScheduleSettings *V3SourceScheduleSettings    `json:"scheduleSettings,omitempty"`
	SelfUri          string                       `json:"selfUri,omitempty"`
	Status           string                       `json:"status,omitempty"`
	TriggerType      string                       `json:"triggerType,omitempty"`
	Type             string                       `json:"type,omitempty"`
}

type V3SourceExpandableListResponse struct {
	Connection   *ConnectionResponse          `json:"connection,omitempty"`
	ConnectionId string                       `json:"connectionId,omitempty"`
	CreatedBy    *UserReference               `json:"createdBy,omitempty"`
	DateCreated  string                       `json:"dateCreated,omitempty"`
	DateModified string                       `json:"dateModified,omitempty"`
	Error        *ErrorBody                   `json:"error,omitempty"`
	Id           string                       `json:"id,omitempty"`
	LastSync     *V3SourceLastSynchronization `json:"lastSync,omitempty"`
	ModifiedBy   *UserReference               `json:"modifiedBy,omitempty"`
	Name         string                       `json:"name,omitempty"`
	SelfUri      string                       `json:"selfUri,omitempty"`
	Status       string                       `json:"status,omitempty"`
	TriggerType  string                       `json:"triggerType,omitempty"`
	Type         string                       `json:"type,omitempty"`
}

type V3SourceExpandableListing struct {
	Entities []*V3SourceExpandableListResponse `json:"entities,omitempty"`
}

type V3SourceExpandableResponse struct {
	Connection       *ConnectionResponse          `json:"connection,omitempty"`
	ConnectionId     string                       `json:"connectionId,omitempty"`
	CreatedBy        *UserReference               `json:"createdBy,omitempty"`
	DateCreated      string                       `json:"dateCreated,omitempty"`
	DateModified     string                       `json:"dateModified,omitempty"`
	Error            *ErrorBody                   `json:"error,omitempty"`
	FilterDetails    *V3SourceFilterDetails       `json:"filterDetails,omitempty"`
	Filters          *V3SourceFilter              `json:"filters,omitempty"`
	Id               string                       `json:"id,omitempty"`
	LastSync         *V3SourceLastSynchronization `json:"lastSync,omitempty"`
	ModifiedBy       *UserReference               `json:"modifiedBy,omitempty"`
	Name             string                       `json:"name,omitempty"`
	ScheduleSettings *V3SourceScheduleSettings    `json:"scheduleSettings,omitempty"`
	SelfUri          string                       `json:"selfUri,omitempty"`
	Status           string                       `json:"status,omitempty"`
	TriggerType      string                       `json:"triggerType,omitempty"`
	Type             string                       `json:"type,omitempty"`
}

type V3SourceFileCountEntry struct {
	FileNames             []string     `json:"fileNames,omitempty"`
	SelectedTagsFileCount int          `json:"selectedTagsFileCount,omitempty"`
	Source                *V3SourceRef `json:"source,omitempty"`
	TotalFileCount        int          `json:"totalFileCount,omitempty"`
}

type V3SourceFileCountsRequest struct {
	Filter           *V3SourceTagFilter `json:"filter,omitempty"`
	IncludeFileNames bool               `json:"includeFileNames,omitempty"`
	SourceIds        []string           `json:"sourceIds,omitempty"`
}

type V3SourceFileCountsResponse struct {
	Entities []*V3SourceFileCountEntry `json:"entities,omitempty"`
}

type V3SourceFilter struct {
	Folders []string `json:"folders,omitempty"`
	Site    string   `json:"site,omitempty"`
}

type V3SourceFilterDetails struct {
	Folders []*V3SourceFolderDetails `json:"folders,omitempty"`
	Site    *V3SourceSiteDetails     `json:"site,omitempty"`
}

type V3SourceFolderDetails struct {
	FullPath string `json:"fullPath,omitempty"`
	Id       string `json:"id,omitempty"`
	Name     string `json:"name,omitempty"`
}

type V3SourceLastSynchronization struct {
	DateEnd                 string                       `json:"dateEnd,omitempty"`
	DateSourceIntervalEnd   string                       `json:"dateSourceIntervalEnd,omitempty"`
	DateSourceIntervalStart string                       `json:"dateSourceIntervalStart,omitempty"`
	DateStart               string                       `json:"dateStart,omitempty"`
	Error                   *ErrorBody                   `json:"error,omitempty"`
	Id                      string                       `json:"id,omitempty"`
	IngestionStatus         string                       `json:"ingestionStatus,omitempty"`
	SelfUri                 string                       `json:"selfUri,omitempty"`
	Statistics              *V3SynchronizationStatistics `json:"statistics,omitempty"`
	Status                  string                       `json:"status,omitempty"`
	TriggerType             string                       `json:"triggerType,omitempty"`
}

type V3SourceRef struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type V3SourceScheduleSettings struct {
	DateStart string `json:"dateStart,omitempty"`
	Period    int    `json:"period,omitempty"`
}

type V3SourceSiteDetails struct {
	Id   string `json:"id,omitempty"`
	Name string `json:"name,omitempty"`
}

type V3SourceTagFilter struct {
	AllOf       []string   `json:"allOf,omitempty"`
	AnyOfGroups [][]string `json:"anyOfGroups,omitempty"`
	NoneOf      []string   `json:"noneOf,omitempty"`
}

type V3SourceTagResponse struct {
	Name string `json:"name,omitempty"`
}

type V3SourceTagsGroupedEntry struct {
	Source *V3SourceRef           `json:"source,omitempty"`
	Tags   []*V3SourceTagResponse `json:"tags,omitempty"`
}

type V3SourceTagsGroupedResponse struct {
	Entities   []*V3SourceTagsGroupedEntry `json:"entities,omitempty"`
	PageCount  int                         `json:"pageCount,omitempty"`
	PageNumber int                         `json:"pageNumber,omitempty"`
	PageSize   int                         `json:"pageSize,omitempty"`
	Total      int64                       `json:"total,omitempty"`
}

type V3SourceUpdateRequest struct {
	Name             string                    `json:"name,omitempty"`
	ScheduleSettings *V3SourceScheduleSettings `json:"scheduleSettings,omitempty"`
	TriggerType      string                    `json:"triggerType,omitempty"`
}

type V3StartManualSyncRequest struct {
	Type string `json:"type,omitempty"`
}

type V3Synchronization struct {
	CreatedBy               *UserReference               `json:"createdBy,omitempty"`
	DateEnd                 string                       `json:"dateEnd,omitempty"`
	DateSourceIntervalEnd   string                       `json:"dateSourceIntervalEnd,omitempty"`
	DateSourceIntervalStart string                       `json:"dateSourceIntervalStart,omitempty"`
	DateStart               string                       `json:"dateStart,omitempty"`
	Error                   *ErrorBody                   `json:"error,omitempty"`
	Id                      string                       `json:"id,omitempty"`
	IngestionStatus         string                       `json:"ingestionStatus,omitempty"`
	SelfUri                 string                       `json:"selfUri,omitempty"`
	Source                  *V3SourceRef                 `json:"source,omitempty"`
	Statistics              *V3SynchronizationStatistics `json:"statistics,omitempty"`
	Status                  string                       `json:"status,omitempty"`
	TriggerType             string                       `json:"triggerType,omitempty"`
	Type                    string                       `json:"type,omitempty"`
}

type V3SynchronizationDeletion struct {
	FileId          string                `json:"fileId,omitempty"`
	FileName        string                `json:"fileName,omitempty"`
	SelfUri         string                `json:"selfUri,omitempty"`
	Synchronization *V3SynchronizationRef `json:"synchronization,omitempty"`
}

type V3SynchronizationDeletionListing struct {
	Entities    []*V3SynchronizationDeletion `json:"entities,omitempty"`
	NextUri     string                       `json:"nextUri,omitempty"`
	PreviousUri string                       `json:"previousUri,omitempty"`
	SelfUri     string                       `json:"selfUri,omitempty"`
}

type V3SynchronizationFileDeletionRequest struct {
	FileId   string `json:"fileId,omitempty"`
	FileName string `json:"fileName,omitempty"`
}

type V3SynchronizationListing struct {
	Entities    []*V3Synchronization `json:"entities,omitempty"`
	NextUri     string               `json:"nextUri,omitempty"`
	PreviousUri string               `json:"previousUri,omitempty"`
	SelfUri     string               `json:"selfUri,omitempty"`
}

type V3SynchronizationRef struct {
	Id      string       `json:"id,omitempty"`
	SelfUri string       `json:"selfUri,omitempty"`
	Source  *V3SourceRef `json:"source,omitempty"`
}

type V3SynchronizationStatistics struct {
	FailedItemCount       int `json:"failedItemCount,omitempty"`
	SynchronizedItemCount int `json:"synchronizedItemCount,omitempty"`
}

type V3SynchronizationUpdateRequest struct {
	Status string `json:"status,omitempty"`
}

type V3SynchronizationUpload struct {
	FileId          string                           `json:"fileId,omitempty"`
	FileName        string                           `json:"fileName,omitempty"`
	Metadata        *V3SynchronizationUploadMetadata `json:"metadata,omitempty"`
	SelfUri         string                           `json:"selfUri,omitempty"`
	Synchronization *V3SynchronizationRef            `json:"synchronization,omitempty"`
}

type V3SynchronizationUploadListing struct {
	Entities    []*V3SynchronizationUpload `json:"entities,omitempty"`
	NextUri     string                     `json:"nextUri,omitempty"`
	PreviousUri string                     `json:"previousUri,omitempty"`
	SelfUri     string                     `json:"selfUri,omitempty"`
}

type V3SynchronizationUploadMetadata struct {
	OriginUri string       `json:"originUri,omitempty"`
	Tags      []*FabricTag `json:"tags,omitempty"`
}

type V3SynchronizationUploadUrlRequest struct {
	ContentLength int                              `json:"contentLength,omitempty"`
	ContentMd5    string                           `json:"contentMd5,omitempty"`
	ContentType   string                           `json:"contentType,omitempty"`
	FileName      string                           `json:"fileName,omitempty"`
	Metadata      *V3SynchronizationUploadMetadata `json:"metadata,omitempty"`
}

type V3SynchronizationUploadUrlResponse struct {
	FileId          string                           `json:"fileId,omitempty"`
	FileName        string                           `json:"fileName,omitempty"`
	Headers         map[string]any                   `json:"headers,omitempty"`
	Metadata        *V3SynchronizationUploadMetadata `json:"metadata,omitempty"`
	SelfUri         string                           `json:"selfUri,omitempty"`
	Synchronization *V3SynchronizationRef            `json:"synchronization,omitempty"`
	Url             string                           `json:"url,omitempty"`
}

type WritableEntity struct {
	Id string `json:"id,omitempty"`
}

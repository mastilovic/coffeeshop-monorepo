package model

import "time"

type RoleType string

const (
	RoleTypeUser      RoleType = "USER"
	RoleTypeAdmin     RoleType = "ADMIN"
	RoleTypeShopOwner RoleType = "SHOP_OWNER"
)

type Role struct {
	ID   string   `gorm:"type:uuid;primaryKey" json:"id"`
	Name string   `gorm:"not null" json:"name"`
	Type RoleType `gorm:"not null" json:"type"`
}

func (Role) TableName() string { return "roles" }

type Contact struct {
	ID     string `gorm:"type:uuid;primaryKey" json:"id"`
	ShopID string `gorm:"type:uuid;not null" json:"shopId"`
}

func (Contact) TableName() string { return "contacts" }

type Table struct {
	ID       string `gorm:"type:uuid;primaryKey" json:"id"`
	Number   int    `gorm:"not null" json:"number"`
	Capacity int    `gorm:"not null" json:"capacity"`
	ShopID   string `gorm:"type:uuid;not null" json:"shopId"`
}

func (Table) TableName() string { return "tables" }

type LoyaltyPlanType string

const (
	LoyaltyPlanTypeBasic   LoyaltyPlanType = "BASIC"
	LoyaltyPlanTypePremium LoyaltyPlanType = "PREMIUM"
	LoyaltyPlanTypeVIP     LoyaltyPlanType = "VIP"
)

type LoyaltyPlan struct {
	ID          string          `gorm:"type:uuid;primaryKey" json:"id"`
	Name        string          `gorm:"not null" json:"name"`
	Description string          `json:"description"`
	Type        LoyaltyPlanType `gorm:"not null" json:"type"`
}

func (LoyaltyPlan) TableName() string { return "loyalty_plan" }

type Menu struct {
	ID        string    `gorm:"type:uuid;primaryKey" json:"id"`
	Label     *string   `json:"label"`
	CreatedAt time.Time `gorm:"autoCreateTime" json:"createdAt"`
	ShopID    string    `gorm:"type:uuid;not null" json:"shopId"`
	Current   bool      `gorm:"default:false" json:"current"`
}

func (Menu) TableName() string { return "menu" }

type MenuItemType string

const (
	MenuItemTypeFood    MenuItemType = "FOOD"
	MenuItemTypeDrink   MenuItemType = "DRINK"
	MenuItemTypeDessert MenuItemType = "DESSERT"
	MenuItemTypeOther   MenuItemType = "OTHER"
)

type MenuItem struct {
	ID            string       `gorm:"type:uuid;primaryKey" json:"id"`
	Name          string       `gorm:"not null" json:"name"`
	Description   string       `json:"description"`
	Price         float64      `gorm:"not null" json:"price"`
	PriceCurrency string       `gorm:"not null" json:"priceCurrency"`
	ImageURL      string       `json:"imageUrl"`
	ItemType      MenuItemType `gorm:"not null" json:"itemType"`
	MenuID        string       `gorm:"type:uuid;not null" json:"menuId"`
}

func (MenuItem) TableName() string { return "menu_item" }

type Shop struct {
	ID            string  `gorm:"column:id;primaryKey" json:"id"`
	Name          string  `gorm:"column:name" json:"name"`
	Address       string  `gorm:"column:address" json:"address"`
	City          string  `gorm:"column:city" json:"city"`
	PhoneNumber   string  `gorm:"column:phone_number" json:"phoneNumber"`
	Email         string  `gorm:"column:email" json:"email"`
	CurrentMenuID *string `gorm:"column:current_menu_id" json:"-"`
	LoyaltyPlanID *string `gorm:"column:loyalty_plan_id" json:"-"`
}

func (Shop) TableName() string { return "shop" }

const (
	RelationshipTypeOwner    = "OWNER"
	RelationshipTypeEmployee = "EMPLOYEE"
	RelationshipTypeFavourite = "FAVOURITE"
)

type UserShop struct {
	ID               string `gorm:"column:id;primaryKey" json:"id"`
	UserID           string `gorm:"column:user_id" json:"userId"`
	ShopID           string `gorm:"column:shop_id" json:"shopId"`
	RelationshipType string `gorm:"column:relationship_type" json:"relationshipType"`
}

func (UserShop) TableName() string { return "user_shop" }

type Review struct {
	ID              string  `gorm:"column:id;primaryKey" json:"id"`
	Title           string  `gorm:"column:title" json:"title"`
	Description     string  `gorm:"column:description" json:"description"`
	Rating          int     `gorm:"column:rating" json:"rating"`
	ReviewDate      string  `gorm:"column:review_date" json:"reviewDate"`
	CommentsEnabled bool    `gorm:"column:comments_enabled" json:"commentsEnabled"`
	UserID          *string `gorm:"column:user_id" json:"userId"`
	ShopID          *string `gorm:"column:shop_id" json:"shopId"`
}

func (Review) TableName() string { return "review" }

type ReviewComment struct {
	ID        string  `gorm:"column:id;primaryKey" json:"id"`
	Body      string  `gorm:"column:body" json:"body"`
	CreatedAt string  `gorm:"column:created_at" json:"createdAt"`
	UserID    *string `gorm:"column:user_id" json:"userId"`
	ReviewID  *string `gorm:"column:review_id" json:"reviewId"`
}

func (ReviewComment) TableName() string { return "review_comment" }

type CommunityPost struct {
	ID        string  `gorm:"column:id;primaryKey" json:"id"`
	Body      string  `gorm:"column:body" json:"body"`
	CreatedAt string  `gorm:"column:created_at" json:"createdAt"`
	Type      string  `gorm:"column:type" json:"type"`
	Pinned    bool    `gorm:"column:pinned" json:"pinned"`
	AuthorID  *string `gorm:"column:author_id" json:"authorId"`
	ShopID    *string `gorm:"column:shop_id" json:"shopId"`
}

func (CommunityPost) TableName() string { return "community_post" }

type Event struct {
	EventID     string  `gorm:"column:event_id;primaryKey" json:"eventId"`
	EventName   string  `gorm:"column:event_name" json:"eventName"`
	EventDate   string  `gorm:"column:event_date" json:"eventDate"`
	Description string  `gorm:"column:description" json:"description"`
	ShopID      *string `gorm:"column:shop_id" json:"shopId"`
}

func (Event) TableName() string { return "event" }

type Reservation struct {
	ID                   string  `gorm:"column:id;primaryKey" json:"id"`
	PartySize            int     `gorm:"column:party_size" json:"partySize"`
	UserID               *string `gorm:"column:user_id" json:"userId"`
	ShopID               *string `gorm:"column:shop_id" json:"shopId"`
	TableID              *string `gorm:"column:table_id" json:"tableId"`
	EventID              *string `gorm:"column:event_id" json:"eventId"`
	ReservationRequestID *string `gorm:"column:reservation_request_id" json:"reservationRequestId"`
}

func (Reservation) TableName() string { return "reservations" }

type ReservationRequest struct {
	ID        string  `gorm:"column:id;primaryKey" json:"id"`
	PartySize int     `gorm:"column:party_size" json:"partySize"`
	Status    string  `gorm:"column:status" json:"status"`
	UserID    *string `gorm:"column:user_id" json:"userId"`
	ShopID    *string `gorm:"column:shop_id" json:"shopId"`
	EventID   *string `gorm:"column:event_id" json:"eventId"`
}

func (ReservationRequest) TableName() string { return "reservation_request" }

type StampCardStatus string

const (
	StampCardStatusOpen     StampCardStatus = "OPEN"
	StampCardStatusRedeemed StampCardStatus = "REDEEMED"
)

type StampEventType string

const (
	StampEventTypeStamp  StampEventType = "STAMP"
	StampEventTypeRedeem StampEventType = "REDEEM"
)

type StampProgram struct {
	ID             string    `gorm:"column:id;primaryKey" json:"id"`
	ShopID         string    `gorm:"column:shop_id;uniqueIndex;not null" json:"shopId"`
	StampsRequired int       `gorm:"column:stamps_required;not null" json:"stampsRequired"`
	Active         bool      `gorm:"column:active;not null;default:true" json:"active"`
	CreatedAt      time.Time `gorm:"column:created_at;autoCreateTime" json:"createdAt"`
	UpdatedAt      time.Time `gorm:"column:updated_at;autoUpdateTime" json:"updatedAt"`
}

func (StampProgram) TableName() string { return "stamp_program" }

type StampHolder struct {
	ID                   string    `gorm:"column:id;primaryKey" json:"id"`
	AuthenticationToken  string    `gorm:"column:authentication_token;uniqueIndex;not null" json:"-"`
	UserID               *string   `gorm:"column:user_id" json:"userId,omitempty"`
	CreatedAt            time.Time `gorm:"column:created_at;autoCreateTime" json:"createdAt"`
}

func (StampHolder) TableName() string { return "stamp_holder" }

type StampCard struct {
	ID             string          `gorm:"column:id;primaryKey" json:"id"`
	ShopID         string          `gorm:"column:shop_id;not null;index" json:"shopId"`
	StampHolderID  string          `gorm:"column:stamp_holder_id;not null" json:"stampHolderId"`
	Serial         string          `gorm:"column:serial;uniqueIndex;not null" json:"serial"`
	StampsCount    int             `gorm:"column:stamps_count;not null;default:0" json:"stampsCount"`
	StampsRequired int             `gorm:"column:stamps_required;not null" json:"stampsRequired"`
	Status         StampCardStatus `gorm:"column:status;not null" json:"status"`
	CreatedAt      time.Time       `gorm:"column:created_at;autoCreateTime" json:"createdAt"`
	UpdatedAt      time.Time       `gorm:"column:updated_at;autoUpdateTime" json:"updatedAt"`
}

func (StampCard) TableName() string { return "stamp_card" }

type StampEvent struct {
	ID          string         `gorm:"column:id;primaryKey" json:"id"`
	StampCardID string         `gorm:"column:stamp_card_id;not null" json:"stampCardId"`
	ShopID      string         `gorm:"column:shop_id;not null;index" json:"shopId"`
	EventType   StampEventType `gorm:"column:event_type;not null" json:"eventType"`
	ActorUserID *string        `gorm:"column:actor_user_id" json:"actorUserId,omitempty"`
	CreatedAt   time.Time      `gorm:"column:created_at;autoCreateTime" json:"createdAt"`
}

func (StampEvent) TableName() string { return "stamp_event" }

type StampPassDevice struct {
	ID              string    `gorm:"column:id;primaryKey" json:"id"`
	DeviceLibraryID string    `gorm:"column:device_library_id;not null;index" json:"deviceLibraryId"`
	PushToken       string    `gorm:"column:push_token;not null" json:"-"`
	Serial          string    `gorm:"column:serial;not null;index" json:"serial"`
	CreatedAt       time.Time `gorm:"column:created_at;autoCreateTime" json:"createdAt"`
}

func (StampPassDevice) TableName() string { return "stamp_pass_device" }

type UserNotification struct {
	ID        string     `gorm:"column:id;primaryKey" json:"id"`
	UserID    string     `gorm:"column:user_id;not null;index" json:"userId"`
	Type      string     `gorm:"column:notification_type;not null" json:"type"`
	Title     string     `gorm:"column:title;not null" json:"title"`
	Body      string     `gorm:"column:body;not null" json:"body"`
	DeepLink  string     `gorm:"column:deep_link" json:"deepLink"`
	ReadAt    *time.Time `gorm:"column:read_at" json:"readAt,omitempty"`
	CreatedAt time.Time  `gorm:"column:created_at;autoCreateTime" json:"createdAt"`
}

func (UserNotification) TableName() string { return "user_notification" }

type UserPushDevice struct {
	ID        string    `gorm:"column:id;primaryKey" json:"id"`
	UserID    string    `gorm:"column:user_id;not null;index" json:"userId"`
	DeviceID  string    `gorm:"column:device_id;not null" json:"deviceId"`
	Token     string    `gorm:"column:token;not null" json:"-"`
	Platform  string    `gorm:"column:platform;not null" json:"platform"`
	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime" json:"createdAt"`
	UpdatedAt time.Time `gorm:"column:updated_at;autoUpdateTime" json:"updatedAt"`
}

func (UserPushDevice) TableName() string { return "user_push_device" }

const (
	RetentionOfferBirthday = "BIRTHDAY"
	RetentionOfferCampaign = "CAMPAIGN"
	RetentionOfferOpen     = "OPEN"
	RetentionOfferRedeemed = "REDEEMED"
	RetentionOfferExpired  = "EXPIRED"
)

type RetentionCampaign struct {
	ID        string     `gorm:"column:id;primaryKey" json:"id"`
	ShopID    string     `gorm:"column:shop_id;not null;index" json:"shopId"`
	Message   string     `gorm:"column:message;not null" json:"message"`
	PerkTitle string     `gorm:"column:perk_title" json:"perkTitle,omitempty"`
	ExpiresAt *time.Time `gorm:"column:expires_at" json:"expiresAt,omitempty"`
	CreatedBy *string    `gorm:"column:created_by" json:"createdBy,omitempty"`
	CreatedAt time.Time  `gorm:"column:created_at;autoCreateTime" json:"createdAt"`
}

func (RetentionCampaign) TableName() string { return "retention_campaign" }

type RetentionOffer struct {
	ID           string     `gorm:"column:id;primaryKey" json:"id"`
	ShopID       string     `gorm:"column:shop_id;not null;index" json:"shopId"`
	UserID       string     `gorm:"column:user_id;not null;index" json:"userId"`
	OfferType    string     `gorm:"column:offer_type;not null" json:"offerType"`
	Status       string     `gorm:"column:status;not null" json:"status"`
	CampaignID   *string    `gorm:"column:campaign_id" json:"campaignId,omitempty"`
	Title        string     `gorm:"column:title;not null" json:"title"`
	Body         string     `gorm:"column:body;not null" json:"body"`
	ExpiresAt    *time.Time `gorm:"column:expires_at" json:"expiresAt,omitempty"`
	BirthdayYear *int       `gorm:"column:birthday_year" json:"birthdayYear,omitempty"`
	RedeemedAt   *time.Time `gorm:"column:redeemed_at" json:"redeemedAt,omitempty"`
	RedeemedBy   *string    `gorm:"column:redeemed_by" json:"redeemedBy,omitempty"`
	CreatedAt    time.Time  `gorm:"column:created_at;autoCreateTime" json:"createdAt"`
}

func (RetentionOffer) TableName() string { return "retention_offer" }

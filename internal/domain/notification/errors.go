package notification

import "errors"

var ErrInvalidTitle = errors.New("title is required")
var ErrInvalidContent = errors.New("content is required")
var ErrInvalidChannel = errors.New("channel is required")
var ErrInvalidChannelValue = errors.New("channel must be email, sms or push")
var ErrNotFound = errors.New("notification not found")
var ErrInvalidID = errors.New("id is required")
var ErrInvalidUserID = errors.New("userID is required")
var ErrForbidden = errors.New("forbidden")
var ErrInvalidRecipient = errors.New("invalid recipient")
var ErrSMSContentTooLong = errors.New("sms content is too long")
var ErrInvalidDeviceToken = errors.New("invalid device token")

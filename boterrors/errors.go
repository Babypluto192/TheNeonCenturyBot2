package boterrors

import "errors"

var UserPermanentlyBanned = errors.New("user is permanently banned")
var UserIsNotBanned = errors.New("user is not banned")
var UserIsAlreadyBanned = errors.New("user is already banned")
var UserIsNotAdmin = errors.New("user is not admin")
var CantBanAdmin = errors.New("user can not ban admin")
var CantUnbanAdmin = errors.New("user can not unban admin")
var WrongDurationProvided = errors.New("wrong duration provided")
var NoDurationProvided = errors.New("no duration provided")

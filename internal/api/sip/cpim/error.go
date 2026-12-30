package cpim

import "errors"

var ErrNotACpimMessage = errors.New("not a cpim message")
var ErrContentLengthDoesNotMatch = errors.New("content length does not match")

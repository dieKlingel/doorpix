package camera

// #cgo pkg-config: --static libpjproject
// #include "driver.h"
// #include "stream.h"
import "C"
import (
	"log/slog"
	"math/rand/v2"
	"sync"

	"github.com/dieklingel/doorpix/internal/media/camera"
)

const (
	PJ_SUCCESS = 0
	PJ_FAILURE = 1

	DRIVER_NAME = "github.com/dieklingel/doorpix"
)

type Webcam interface {
	Start() (camera.Stream, error)
}

type CameraDriver struct {
	webcam   Webcam
	sessions map[int32]camera.Stream
	mutex    sync.Mutex
}

var driver *CameraDriver = nil

func Register(name string, webcam Webcam) error {
	if driver != nil {
		return ErrAlreadyInitialized
	}

	driver = &CameraDriver{
		webcam:   webcam,
		sessions: make(map[int32]camera.Stream),
	}

	status := C.Register(C.factory_options{
		width:              720,
		height:             480,
		framerate:          15,
		name:               C.CString(name),
		name_length:        C.int(len(name)),
		driver_name:        C.CString(DRIVER_NAME),
		driver_name_length: C.int(len(DRIVER_NAME)),
	})

	if status == PJ_SUCCESS {
		return nil
	}

	return ErrRegistrationFailed
}

//export go_stream_start
func go_stream_start(ptr *C.stream_t) C.int {
	driver.mutex.Lock()
	defer driver.mutex.Unlock()

	id := rand.Int32()
	slog.Debug("pjsua-camera-driver: start a new stream", "id", id, "driver", DRIVER_NAME)
	ptr.id = C.int(id)

	session, err := driver.webcam.Start()

	if err != nil {
		slog.Debug("driver: failed to start stream", "id", id, "error", err.Error())
		return PJ_FAILURE
	}

	if _, exists := driver.sessions[id]; exists {
		panic("Ooh, wanted to start a stream with an id, which already exists. id=" + string(id))
	}

	driver.sessions[id] = session
	return PJ_SUCCESS
}

//export go_stream_stop
func go_stream_stop(ptr *C.stream_t) C.int {
	driver.mutex.Lock()
	defer driver.mutex.Unlock()

	id := int32(ptr.id)
	slog.Debug("pjsua-camera-driver: stop a camera stream", "id", id, "driver", DRIVER_NAME)

	session, exists := driver.sessions[id]
	if !exists {
		return PJ_SUCCESS
	}

	err := session.Stop()
	if err != nil {
		slog.Debug("pjsua-camera-driver: failed to stop stream", "error", err)
		return PJ_FAILURE
	}

	delete(driver.sessions, id)
	return PJ_SUCCESS
}

//export go_stream_get_frame
func go_stream_get_frame(streamPtr *C.stream_t, framePtr *C.pjmedia_frame) C.int {
	driver.mutex.Lock()
	defer driver.mutex.Unlock()

	id := int32(streamPtr.id)

	session, exists := driver.sessions[id]
	if !exists {
		return PJ_FAILURE
	}

	frame, ok := <-session.Frame()
	if !ok {
		slog.Debug("pjsua-camera-driver: failed to get frame from stream, because the channel is already closed")
		return PJ_FAILURE
	}

	expectedSize := int(framePtr.size)
	recivedSize := len(frame)

	usedSize := min(expectedSize, recivedSize)
	if expectedSize != recivedSize {
		slog.Warn("pjsua-camera-driver: video frame size mismatch", "expected", expectedSize, "recived", recivedSize)
	}

	// The buffer size has to be of a size, that the whole image fits in it.
	// The image is encoded in I420/YUV where 1,5 bytes per pixel are neccessary.
	// If the image has a size of 1920x1080 the buffer size has to be
	//   1920 * 1080 * 1,5 = 3.110.400 bytes
	bufferPtr := (*[3_110_400]C.uchar)(framePtr.buf)
	for i := range usedSize {
		bufferPtr[i] = (C.uchar)(frame[i])
	}
	return PJ_SUCCESS
}

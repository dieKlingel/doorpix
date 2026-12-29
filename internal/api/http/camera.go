package http

import (
	"log/slog"
	"net/http"
)

func (s *Server) getCameraStream(w http.ResponseWriter, r *http.Request) {
	slog.DebugContext(r.Context(), "http: get camera stream")

	if s.camera == nil {
		http.Error(w, "camera not configured", http.StatusPreconditionFailed)
		return
	}

	stream, err := s.camera.Start()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	defer func() {
		err = stream.Stop()
		if err != nil {
			slog.Error("http: error stopping camera", "error", err)
		}
	}()

	w.Header().Set("Content-Type", "multipart/x-mixed-replace; boundary=frame")
	for {
		select {
		case <-r.Context().Done():
			return
		case frame, ok := <-stream.Frame():
			if !ok {
				slog.Warn("http: no frame was received from the camera, canceling the stream")
				break
			}

			w.Write([]byte("--frame\n"))
			w.Write([]byte("Content-Type: image/jpeg\n\n"))
			w.Write(frame)
			w.Write([]byte("\n"))
		}
	}
}

func (s *Server) getCameraSnapshot(w http.ResponseWriter, r *http.Request) {
	slog.DebugContext(r.Context(), "http: get camera snapshot")

	if s.camera == nil {
		http.Error(w, "camera not configured", http.StatusPreconditionRequired)
		return
	}

	session, err := s.camera.Start()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer func() {
		err = session.Stop()
		if err != nil {
			slog.Error("http: error stopping webcam", "error", err)
		}
	}()

	select {
	case <-r.Context().Done():
		return
	case frame, ok := <-session.Frame():
		if !ok {
			http.Error(w, "no frame", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "image/jpeg")
		w.Write(frame)
	}
}

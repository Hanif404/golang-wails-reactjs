package synchandler

import (
	"golang-wails-reactjs/backend/domain/sync"
	"golang-wails-reactjs/backend/pkg/wrapper"
)

type Handler struct {
	service sync.Service
}

func New(s sync.Service) *Handler {
	return &Handler{
		service: s,
	}
}

func (h *Handler) PostUploadData(email string) string {
	err := h.service.SyncUploadData(email)
	if err != nil {
		return wrapper.Response(false, err.Error(), nil)
	}
	return wrapper.Response(true, "Upload Data Success", nil)
}

func (h *Handler) PostDownloadData(email string) string {
	err := h.service.SyncDownloadData(email)
	if err != nil {
		return wrapper.Response(false, err.Error(), nil)
	}
	return wrapper.Response(true, "Download Data Success", nil)
}

func (h *Handler) GetDatas() string {
	result, err := h.service.GetDatas()
	if err != nil {
		return wrapper.Response(false, err.Error(), nil)
	}
	return wrapper.Response(true, "Get Data Success", result)
}

func (h *Handler) GetData(id int) string {
	result, err := h.service.GetData(id)
	if err != nil {
		return wrapper.Response(false, err.Error(), nil)
	}
	return wrapper.Response(true, "Get Data by Id Success", result)
}

func (h *Handler) GetDataDetails(id int) string {
	result, err := h.service.GetDataDetails(id)
	if err != nil {
		return wrapper.Response(false, err.Error(), nil)
	}
	return wrapper.Response(true, "Get Data Success", result)
}

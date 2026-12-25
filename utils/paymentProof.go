package utils

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"
)

const MaxPaymentProofSize int64 = 5 << 20

const paymentProofDirectory = "app/private/payment-proof"

func SavePaymentProof(header *multipart.FileHeader) (string, error) {
	if header == nil || header.Size <= 0 {
		return "", errors.New("file bukti kosong")
	}
	if header.Size > MaxPaymentProofSize {
		return "", errors.New("ukuran bukti pembayaran maksimal 5 MB")
	}

	file, err := header.Open()
	if err != nil {
		return "", err
	}
	defer file.Close()

	sniff := make([]byte, 512)
	n, readErr := io.ReadFull(file, sniff)
	if readErr != nil && !errors.Is(readErr, io.EOF) && !errors.Is(readErr, io.ErrUnexpectedEOF) {
		return "", readErr
	}
	sniff = sniff[:n]
	mimeType, extension := paymentProofType(sniff)
	if mimeType == "" {
		return "", errors.New("format bukti pembayaran harus JPEG, PNG, WebP, atau PDF")
	}
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return "", err
	}

	if err := os.MkdirAll(filepath.Join("storage", filepath.FromSlash(paymentProofDirectory)), 0750); err != nil {
		return "", err
	}
	var randomName [16]byte
	if _, err := rand.Read(randomName[:]); err != nil {
		return "", err
	}
	filename := hex.EncodeToString(randomName[:]) + extension
	relativePath := filepath.ToSlash(filepath.Join(filepath.FromSlash(paymentProofDirectory), filename))
	absolutePath, err := paymentProofAbsolutePath(relativePath)
	if err != nil {
		return "", err
	}

	destination, err := os.OpenFile(absolutePath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return "", err
	}
	defer destination.Close()

	written, err := io.Copy(destination, io.LimitReader(file, MaxPaymentProofSize+1))
	if err != nil {
		_ = os.Remove(absolutePath)
		return "", err
	}
	if written > MaxPaymentProofSize {
		_ = os.Remove(absolutePath)
		return "", errors.New("ukuran bukti pembayaran maksimal 5 MB")
	}
	if err := destination.Sync(); err != nil {
		_ = os.Remove(absolutePath)
		return "", err
	}

	_ = mimeType // MIME is derived from file content; extension is canonicalized above.
	return relativePath, nil
}

func PaymentProofAbsolutePath(relativePath string) (string, error) {
	return paymentProofAbsolutePath(relativePath)
}

func RemovePaymentProof(relativePath string) error {
	path, err := paymentProofAbsolutePath(relativePath)
	if err != nil {
		return err
	}
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

func paymentProofAbsolutePath(relativePath string) (string, error) {
	cleanPath := filepath.Clean(filepath.FromSlash(relativePath))
	if filepath.IsAbs(cleanPath) || cleanPath == "." || cleanPath == ".." || strings.HasPrefix(cleanPath, ".."+string(filepath.Separator)) {
		return "", errors.New("path bukti pembayaran tidak valid")
	}

	storageDirectory := filepath.FromSlash(paymentProofDirectory)
	storedDirectory := filepath.Dir(cleanPath)
	if storedDirectory != storageDirectory && storedDirectory != "payment-proofs" {
		return "", errors.New("path bukti pembayaran tidak valid")
	}
	root, err := filepath.Abs(filepath.Join("storage", storageDirectory))
	if err != nil {
		return "", err
	}
	path := filepath.Join(root, filepath.Base(cleanPath))
	rel, err := filepath.Rel(root, path)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", errors.New("path bukti pembayaran tidak valid")
	}
	return path, nil
}

func paymentProofType(content []byte) (mimeType, extension string) {
	switch {
	case bytes.HasPrefix(content, []byte("\xFF\xD8\xFF")):
		return "image/jpeg", ".jpg"
	case bytes.HasPrefix(content, []byte("\x89PNG\r\n\x1a\n")):
		return "image/png", ".png"
	case len(content) >= 12 && string(content[:4]) == "RIFF" && string(content[8:12]) == "WEBP":
		return "image/webp", ".webp"
	case bytes.HasPrefix(content, []byte("%PDF-")):
		return "application/pdf", ".pdf"
	default:
		return "", ""
	}
}

func PaymentProofContentType(path string) string {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".png":
		return "image/png"
	case ".webp":
		return "image/webp"
	case ".pdf":
		return "application/pdf"
	default:
		return "application/octet-stream"
	}
}

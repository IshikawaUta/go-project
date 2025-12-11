# STAGE 1: Build Aplikasi Go
FROM golang:1.25-alpine AS builder

# Atur direktori kerja di dalam container
WORKDIR /app

# Salin module Go (go.mod dan go.sum) dan unduh dependencies
COPY go.mod ./

# Salin seluruh kode sumber
COPY . .

# Build aplikasi Go sebagai binary statis
# CGO_ENABLED=0 menghasilkan binary yang tidak memerlukan library C, cocok untuk Alpine
RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o /go-portfolio main.go

# STAGE 2: Image Produksi Minimal
# Gunakan image Alpine yang sangat ringan
FROM alpine:latest

# Instal paket yang mungkin diperlukan (meskipun Go binary statis biasanya tidak memerlukannya)
# Jika ada kebutuhan SSL/TLS lebih lanjut, mungkin perlu ca-certificates
RUN apk --no-cache add ca-certificates

# Atur direktori kerja
WORKDIR /root/

# Salin binary yang telah di-build dari Stage 1
COPY --from=builder /go-portfolio .

# Salin folder templates dan static ke image final
# Struktur folder yang diharapkan oleh main.go:
# - templates/
# - static/
COPY templates templates
COPY static static

# Expose port yang digunakan aplikasi Go (port 8080 di main.go)
EXPOSE 8080

# Command untuk menjalankan aplikasi saat container dimulai
CMD ["./go-portfolio"]
FROM golang:1.27 AS build
WORKDIR /src/backend
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/ ./cmd/server ./cmd/release ./cmd/admin

FROM gcr.io/distroless/static-debian13:nonroot
COPY deploy/supabase-ca.crt /
COPY --from=build /out/ /
CMD ["/server"]

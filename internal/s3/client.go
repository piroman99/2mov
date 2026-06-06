package s3

import (
    "bytes"
    "fmt"
    "os"
    "time"
    "log"

    "github.com/aws/aws-sdk-go/aws"
    "github.com/aws/aws-sdk-go/aws/credentials"
    "github.com/aws/aws-sdk-go/aws/session"
    "github.com/aws/aws-sdk-go/service/s3"
)

var (
    bucket   string
    endpoint string
    region   string
    svc      *s3.S3
)

func Init() error {
    bucket = os.Getenv("S3_BUCKET")
    endpoint = os.Getenv("S3_ENDPOINT")
    region = os.Getenv("S3_REGION")
    if region == "" {
        region = "ru-central-1"
    }
    
    sess := session.Must(session.NewSession(&aws.Config{
        Region:           aws.String(region),
        Endpoint:         aws.String(endpoint),
        Credentials: credentials.NewStaticCredentials(
            os.Getenv("S3_ACCESS_KEY"),
            os.Getenv("S3_SECRET_KEY"),
            "",
        ),
        S3ForcePathStyle: aws.Bool(true),
    }))
    
    svc = s3.New(sess)
    return nil
}

// Upload загружает файл в S3 (без сжатия)
func Upload(fileData []byte, orderID, photoType string) (string, error) {
    log.Printf("DEBUG S3: bucket=%s, endpoint=%s", bucket, endpoint)
    key := fmt.Sprintf("orders/%s/%s.jpg", orderID, photoType)
    _, err := svc.PutObject(&s3.PutObjectInput{
        Bucket:      aws.String(bucket),
        Key:         aws.String(key),
        Body:        bytes.NewReader(fileData),
        ContentType: aws.String("image/jpeg"),
    })
    if err != nil {
        return "", fmt.Errorf("upload to S3: %w", err)
    }
    
    req, _ := svc.GetObjectRequest(&s3.GetObjectInput{
        Bucket: aws.String(bucket),
        Key:    aws.String(key),
    })
    return req.Presign(1 * time.Hour)
}

// GetSignedURL возвращает подписанную ссылку на существующее фото
func GetSignedURL(orderID, photoType string) (string, error) {
    key := fmt.Sprintf("orders/%s/%s.jpg", orderID, photoType)
    req, _ := svc.GetObjectRequest(&s3.GetObjectInput{
        Bucket: aws.String(bucket),
        Key:    aws.String(key),
    })
    return req.Presign(1 * time.Hour)
}

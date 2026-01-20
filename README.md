# Perplexity Go SDK

Perplexity API를 위한 **비공식(Unofficial)** Go 라이브러리입니다.
Python 버전인 [perplexity-py](https://github.com/perplexityai/perplexity-py) 프로젝트를 참고하여 Go 언어로 새롭게 구현하였습니다.

## ⚠️ 면책 조항
이 프로젝트는 Perplexity AI의 공식 제품이 아니며, Perplexity AI와 제휴, 승인 또는 후원 관계가 없습니다.

## 설치

```bash
go get github.com/hawoond/perplexity-go
```

## 기능

- **Chat Completions API**: 동기 및 스트리밍 채팅 완성
- **Search API**: 웹 검색 결과 조회
- **에러 처리**: 상태 코드별 커스텀 에러 타입
- **자동 재시도**: 지수 백오프를 사용한 자동 재시도
- **타입 안전성**: 완전한 타입 정의 제공

## 사용 예제

### 기본 사용법

```go
package main

import (
    "context"
    "fmt"
    "log"

    "github.com/hawoond/perplexity-go"
    "github.com/hawoond/perplexity-go/client"
    "github.com/hawoond/perplexity-go/types"
)

func main() {
    client, err := perplexity.NewClient(
        client.WithAPIKey("your-api-key"),
    )
    if err != nil {
        log.Fatal(err)
    }

    ctx := context.Background()
    
    params := types.CompletionCreateParams{
        Messages: []types.ChatMessageInput{
            {
                Role:    types.ChatRoleUser,
                Content: "Tell me about the latest developments in AI",
            },
        },
        Model: "sonar",
    }

    response, err := client.Chat.Completions.Create(ctx, params)
    if err != nil {
        log.Fatal(err)
    }

    fmt.Println(response.ID)
}
```

### 스트리밍 사용법

```go
package main

import (
    "context"
    "fmt"
    "log"

    "github.com/hawoond/perplexity-go"
    "github.com/hawoond/perplexity-go/client"
    "github.com/hawoond/perplexity-go/types"
)

func main() {
    client, err := perplexity.NewClient()
    if err != nil {
        log.Fatal(err)
    }

    ctx := context.Background()
    
    params := types.CompletionCreateParams{
        Messages: []types.ChatMessageInput{
            {
                Role:    types.ChatRoleUser,
                Content: "What is the capital of France?",
            },
        },
        Model: "sonar",
    }

    stream, err := client.Chat.Completions.CreateStream(ctx, params)
    if err != nil {
        log.Fatal(err)
    }
    defer stream.Close()

    for {
        chunk, ok := stream.Next()
        if !ok {
            break
        }
        fmt.Println(chunk.ID)
    }

    if err := stream.Err(); err != nil {
        log.Fatal(err)
    }
}
```

### Search API 사용법

```go
package main

import (
    "context"
    "fmt"
    "log"

    "github.com/hawoond/perplexity-go"
    "github.com/hawoond/perplexity-go/types"
)

func main() {
    client, err := perplexity.NewClient()
    if err != nil {
        log.Fatal(err)
    }

    ctx := context.Background()
    
    maxResults := 5
    params := types.SearchCreateParams{
        Query:      "latest AI developments 2024",
        MaxResults: &maxResults,
    }

    response, err := client.Search.Create(ctx, params)
    if err != nil {
        log.Fatal(err)
    }

    for _, result := range response.Results {
        fmt.Printf("%s: %s\n", result.Title, result.URL)
    }
}
```

## 설정 옵션

```go
client, err := perplexity.NewClient(
    client.WithAPIKey("your-api-key"),
    client.WithBaseURL("https://api.perplexity.ai"),
    client.WithMaxRetries(3),
    client.WithTimeout(30 * time.Second),
)
```

## 환경 변수

API 키는 환경 변수 `PERPLEXITY_API_KEY`로 설정할 수 있습니다:

```bash
export PERPLEXITY_API_KEY="your-api-key"
```

## 에러 처리

```go
response, err := client.Chat.Completions.Create(ctx, params)
if err != nil {
    switch e := err.(type) {
    case *perplexity.AuthenticationError:
        fmt.Println("인증 오류:", e.Message)
    case *perplexity.RateLimitError:
        fmt.Println("요청 제한 초과:", e.Message)
    case *perplexity.APIConnectionError:
        fmt.Println("연결 오류:", e.Message)
    default:
        fmt.Println("기타 오류:", err)
    }
    return
}
```

## 라이선스

이 프로젝트는 Apache License 2.0과 Commons Clause Condition v1.0하에 배포됩니다.
- ✅ 허용: 개인적 사용, 내부 업무용 사용, 교육 목적 사용, 오픈소스 프로젝트에서의 사용
- 🚫 금지: 이 소프트웨어 자체를 유료로 판매하거나, 이 소프트웨어의 기능에 전적으로 의존하는 상용 서비스를 유료로 제공하는 행위

자세한 내용은 LICENSE 파일을 참고하세요.

## 기여

이슈 및 풀 리퀘스트를 환영합니다.

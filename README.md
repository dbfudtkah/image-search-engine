# Image Search Engine

메타데이터 기반 이미지 검색 엔진

## 기술 스택

- **프론트엔드**: React + TypeScript
- **백엔드**: Go + Gin
- **데이터베이스**: PostgreSQL
- **배포**: Docker

## 주요 기능

✅ 이미지 업로드 및 메타데이터 자동 추출
✅ 고급 검색 필터 (날짜, 해상도, 크기, 태그 등)
✅ 이미지 갤러리 뷰
✅ 이미지 상세 정보 표시
✅ 태그 기반 검색
✅ 검색 히스토리

## 프로젝트 구조

```
image-search-engine/
├── backend/              # Go 백엔드
│   ├── main.go
│   ├── go.mod
│   ├── go.sum
│   ├── config/          # 설정 파일
│   ├── models/          # 데이터 모델
│   ├── handlers/        # API 핸들러
│   ├── database/        # DB 연결 및 쿼리
│   └── utils/           # 유틸리티
├── frontend/            # React 프론트엔드
│   ├── src/
│   │   ├── components/
│   │   ├── pages/
│   │   ├── services/
│   │   ├── styles/
│   │   └── App.tsx
│   ├── public/
│   └── package.json
├── docker-compose.yml   # PostgreSQL + 설정
└── README.md
```

## 시작하기

### 필수 설치

- Node.js (v16+)
- Go (v1.19+)
- Docker & Docker Compose

### 백엔드 실행

```bash
cd backend
go mod download
go run main.go
```

### 프론트엔드 실행

```bash
cd frontend
npm install
npm start
```

### PostgreSQL 실행

```bash
docker-compose up -d
```

## API 엔드포인트

### 이미지

- `POST /api/images/upload` - 이미지 업로드
- `GET /api/images` - 이미지 목록 조회
- `GET /api/images/:id` - 이미지 상세 조회
- `DELETE /api/images/:id` - 이미지 삭제

### 검색

- `GET /api/search?q=keyword` - 키워드 검색
- `GET /api/search/advanced` - 고급 검색

### 태그

- `GET /api/tags` - 태그 목록
- `POST /api/tags` - 태그 생성
- `PUT /api/images/:id/tags` - 이미지 태그 추가

## 환경 변수

### Backend (.env)
```
DATABASE_URL=postgres://user:password@localhost:5432/image_search
PORT=8080
JWT_SECRET=your-secret-key
```

### Frontend (.env.local)
```
REACT_APP_API_URL=http://localhost:8080
```

## 라이센스

MIT

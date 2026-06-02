import React, { useState } from 'react';
import axios from 'axios';
import './ImageCard.css';

const API_URL = process.env.REACT_APP_API_URL || 'http://localhost:8080/api';

function ImageCard({ image, onDelete }) {
  const [showDetails, setShowDetails] = useState(false);
  const [deleting, setDeleting] = useState(false);

  const handleDelete = async () => {
    if (window.confirm('이 이미지를 삭제하시겠습니까?')) {
      setDeleting(true);
      try {
        await axios.delete(`${API_URL}/images/${image.id}`);
        onDelete(image.id);
      } catch (error) {
        alert('삭제 실패: ' + error.message);
      } finally {
        setDeleting(false);
      }
    }
  };

  const formatSize = (bytes) => {
    if (bytes === 0) return '0 Bytes';
    const k = 1024;
    const sizes = ['Bytes', 'KB', 'MB', 'GB'];
    const i = Math.floor(Math.log(bytes) / Math.log(k));
    return Math.round((bytes / Math.pow(k, i)) * 100) / 100 + ' ' + sizes[i];
  };

  const formatDate = (dateString) => {
    return new Date(dateString).toLocaleDateString('ko-KR', {
      year: 'numeric',
      month: 'short',
      day: 'numeric',
    });
  };

  return (
    <div className="image-card">
      <div className="image-placeholder">
        <p>📷 {image.originalFilename}</p>
        <p className="resolution">{image.width} x {image.height}</p>
      </div>
      <div className="image-info">
        <h3 title={image.originalFilename}>{image.originalFilename}</h3>
        <p className="meta-info">
          {formatSize(image.fileSize)} • {formatDate(image.createdAt)}
        </p>
      </div>
      <div className="image-actions">
        <button
          className="btn-details"
          onClick={() => setShowDetails(!showDetails)}
        >
          상세정보
        </button>
        <button
          className="btn-delete"
          onClick={handleDelete}
          disabled={deleting}
        >
          {deleting ? '삭제중...' : '삭제'}
        </button>
      </div>
      {showDetails && (
        <div className="details-panel">
          <p><strong>파일명:</strong> {image.originalFilename}</p>
          <p><strong>해상도:</strong> {image.width} x {image.height}</p>
          <p><strong>파일 크기:</strong> {formatSize(image.fileSize)}</p>
          <p><strong>MIME 타입:</strong> {image.mimeType}</p>
          <p><strong>업로드:</strong> {formatDate(image.createdAt)}</p>
        </div>
      )}
    </div>
  );
}

export default ImageCard;

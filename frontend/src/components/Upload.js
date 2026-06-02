import React, { useRef } from 'react';
import axios from 'axios';
import './Upload.css';

const API_URL = process.env.REACT_APP_API_URL || 'http://localhost:8080/api';

function Upload({ onUploadSuccess }) {
  const fileInputRef = useRef(null);
  const [uploading, setUploading] = React.useState(false);
  const [uploadStatus, setUploadStatus] = React.useState('');

  const handleFileChange = async (event) => {
    const file = event.target.files[0];
    if (!file) return;

    setUploading(true);
    setUploadStatus('업로드 중...');

    const formData = new FormData();
    formData.append('file', file);

    try {
      const response = await axios.post(`${API_URL}/images/upload`, formData, {
        headers: {
          'Content-Type': 'multipart/form-data',
        },
      });

      setUploadStatus('업로드 성공!');
      setTimeout(() => setUploadStatus(''), 2000);
      onUploadSuccess();
      fileInputRef.current.value = '';
    } catch (error) {
      setUploadStatus('업로드 실패: ' + (error.response?.data?.error || error.message));
    } finally {
      setUploading(false);
    }
  };

  return (
    <div className="upload-container">
      <h2>📁 이미지 업로드</h2>
      <div className="upload-area">
        <input
          ref={fileInputRef}
          type="file"
          accept="image/*"
          onChange={handleFileChange}
          disabled={uploading}
          className="file-input"
        />
        <label htmlFor="file-input" className="upload-label">
          {uploading ? '업로드 중...' : '이미지를 선택하세요'}
        </label>
      </div>
      {uploadStatus && <p className="upload-status">{uploadStatus}</p>}
    </div>
  );
}

export default Upload;

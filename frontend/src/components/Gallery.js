import React, { useEffect, useState } from 'react';
import axios from 'axios';
import './Gallery.css';
import ImageCard from './ImageCard';

const API_URL = process.env.REACT_APP_API_URL || 'http://localhost:8080/api';

function Gallery({ searchResults }) {
  const [images, setImages] = useState([]);
  const [loading, setLoading] = useState(false);
  const [page, setPage] = useState(1);
  const [totalPages, setTotalPages] = useState(1);

  useEffect(() => {
    fetchImages();
  }, [page, searchResults]);

  const fetchImages = async () => {
    setLoading(true);
    try {
      let response;
      if (searchResults) {
        response = { data: searchResults };
      } else {
        response = await axios.get(`${API_URL}/images?page=${page}&pageSize=12`);
      }

      setImages(response.data.data || []);
      setTotalPages(response.data.totalPages || 1);
    } catch (error) {
      console.error('Failed to fetch images:', error);
    } finally {
      setLoading(false);
    }
  };

  const handleDeleteImage = (id) => {
    setImages(images.filter(img => img.id !== id));
  };

  return (
    <div className="gallery-container">
      {loading ? (
        <p className="loading">이미지를 불러오는 중...</p>
      ) : images.length === 0 ? (
        <p className="no-images">이미지가 없습니다</p>
      ) : (
        <>
          <div className="gallery-grid">
            {images.map((image) => (
              <ImageCard
                key={image.id}
                image={image}
                onDelete={handleDeleteImage}
              />
            ))}
          </div>

          {!searchResults && totalPages > 1 && (
            <div className="pagination">
              <button
                onClick={() => setPage(Math.max(1, page - 1))}
                disabled={page === 1}
              >
                이전
              </button>
              <span>{page} / {totalPages}</span>
              <button
                onClick={() => setPage(Math.min(totalPages, page + 1))}
                disabled={page === totalPages}
              >
                다음
              </button>
            </div>
          )}
        </>
      )}
    </div>
  );
}

export default Gallery;

import React, { useState } from 'react';
import axios from 'axios';
import './Search.css';

const API_URL = process.env.REACT_APP_API_URL || 'http://localhost:8080/api';

function Search({ onSearch }) {
  const [searchType, setSearchType] = useState('simple');
  const [keyword, setKeyword] = useState('');
  const [searching, setSearching] = useState(false);

  // Advanced search fields
  const [startDate, setStartDate] = useState('');
  const [endDate, setEndDate] = useState('');
  const [minWidth, setMinWidth] = useState('');
  const [maxWidth, setMaxWidth] = useState('');
  const [minHeight, setMinHeight] = useState('');
  const [maxHeight, setMaxHeight] = useState('');
  const [minSize, setMinSize] = useState('');
  const [maxSize, setMaxSize] = useState('');
  const [mimeType, setMimeType] = useState('');

  const handleSimpleSearch = async (e) => {
    e.preventDefault();
    if (!keyword.trim()) return;

    setSearching(true);
    try {
      const response = await axios.get(`${API_URL}/search`, {
        params: { q: keyword },
      });
      onSearch(response.data);
    } catch (error) {
      alert('검색 실패: ' + error.message);
    } finally {
      setSearching(false);
    }
  };

  const handleAdvancedSearch = async (e) => {
    e.preventDefault();

    setSearching(true);
    try {
      const params = {};
      if (keyword) params.q = keyword;
      if (startDate) params.startDate = startDate;
      if (endDate) params.endDate = endDate;
      if (minWidth) params.minWidth = minWidth;
      if (maxWidth) params.maxWidth = maxWidth;
      if (minHeight) params.minHeight = minHeight;
      if (maxHeight) params.maxHeight = maxHeight;
      if (minSize) params.minSize = minSize;
      if (maxSize) params.maxSize = maxSize;
      if (mimeType) params.mimeType = mimeType;

      const response = await axios.get(`${API_URL}/search/advanced`, {
        params,
      });
      onSearch(response.data);
    } catch (error) {
      alert('검색 실패: ' + error.message);
    } finally {
      setSearching(false);
    }
  };

  const resetAdvancedSearch = () => {
    setKeyword('');
    setStartDate('');
    setEndDate('');
    setMinWidth('');
    setMaxWidth('');
    setMinHeight('');
    setMaxHeight('');
    setMinSize('');
    setMaxSize('');
    setMimeType('');
  };

  return (
    <div className="search-container">
      <h2>🔍 검색</h2>

      <div className="search-type-selector">
        <button
          className={searchType === 'simple' ? 'active' : ''}
          onClick={() => setSearchType('simple')}
        >
          단순검색
        </button>
        <button
          className={searchType === 'advanced' ? 'active' : ''}
          onClick={() => setSearchType('advanced')}
        >
          고급검색
        </button>
      </div>

      {searchType === 'simple' ? (
        <form onSubmit={handleSimpleSearch} className="search-form">
          <div className="form-group">
            <input
              type="text"
              placeholder="이미지명 또는 태그로 검색..."
              value={keyword}
              onChange={(e) => setKeyword(e.target.value)}
            />
          </div>
          <button type="submit" disabled={searching}>
            {searching ? '검색중...' : '검색'}
          </button>
        </form>
      ) : (
        <form onSubmit={handleAdvancedSearch} className="search-form advanced-form">
          <div className="form-group">
            <label>검색어</label>
            <input
              type="text"
              placeholder="이미지명 또는 태그"
              value={keyword}
              onChange={(e) => setKeyword(e.target.value)}
            />
          </div>

          <div className="form-row">
            <div className="form-group">
              <label>시작 날짜</label>
              <input
                type="date"
                value={startDate}
                onChange={(e) => setStartDate(e.target.value)}
              />
            </div>
            <div className="form-group">
              <label>종료 날짜</label>
              <input
                type="date"
                value={endDate}
                onChange={(e) => setEndDate(e.target.value)}
              />
            </div>
          </div>

          <div className="form-group">
            <label>해상도</label>
            <div className="form-row">
              <input
                type="number"
                placeholder="최소 너비"
                value={minWidth}
                onChange={(e) => setMinWidth(e.target.value)}
              />
              <input
                type="number"
                placeholder="최대 너비"
                value={maxWidth}
                onChange={(e) => setMaxWidth(e.target.value)}
              />
            </div>
            <div className="form-row">
              <input
                type="number"
                placeholder="최소 높이"
                value={minHeight}
                onChange={(e) => setMinHeight(e.target.value)}
              />
              <input
                type="number"
                placeholder="최대 높이"
                value={maxHeight}
                onChange={(e) => setMaxHeight(e.target.value)}
              />
            </div>
          </div>

          <div className="form-group">
            <label>파일 크기</label>
            <div className="form-row">
              <input
                type="number"
                placeholder="최소 (바이트)"
                value={minSize}
                onChange={(e) => setMinSize(e.target.value)}
              />
              <input
                type="number"
                placeholder="최대 (바이트)"
                value={maxSize}
                onChange={(e) => setMaxSize(e.target.value)}
              />
            </div>
          </div>

          <div className="form-group">
            <label>MIME 타입</label>
            <select value={mimeType} onChange={(e) => setMimeType(e.target.value)}>
              <option value="">전체</option>
              <option value="image/jpeg">JPEG</option>
              <option value="image/png">PNG</option>
              <option value="image/gif">GIF</option>
              <option value="image/webp">WebP</option>
            </select>
          </div>

          <div className="form-actions">
            <button type="submit" disabled={searching}>
              {searching ? '검색중...' : '검색'}
            </button>
            <button type="button" className="btn-reset" onClick={resetAdvancedSearch}>
              초기화
            </button>
          </div>
        </form>
      )}
    </div>
  );
}

export default Search;

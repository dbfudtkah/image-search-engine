import React, { useState } from 'react';
import './App.css';
import Upload from './components/Upload';
import Gallery from './components/Gallery';
import Search from './components/Search';

function App() {
  const [refreshKey, setRefreshKey] = useState(0);
  const [searchResults, setSearchResults] = useState(null);

  const handleUploadSuccess = () => {
    setRefreshKey(prev => prev + 1);
    setSearchResults(null);
  };

  const handleSearch = (results) => {
    setSearchResults(results);
  };

  const clearSearch = () => {
    setSearchResults(null);
  };

  return (
    <div className="App">
      <header className="app-header">
        <h1>🖼️ Image Search Engine</h1>
        <p>메타데이터 기반 이미지 검색</p>
      </header>

      <main className="app-main">
        <div className="sidebar">
          <Upload onUploadSuccess={handleUploadSuccess} />
          <Search onSearch={handleSearch} />
          {searchResults && (
            <button className="btn-clear-search" onClick={clearSearch}>
              검색 초기화
            </button>
          )}
        </div>

        <div className="content">
          <Gallery key={refreshKey} searchResults={searchResults} />
        </div>
      </main>
    </div>
  );
}

export default App;

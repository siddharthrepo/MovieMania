import React, { useState } from 'react';
import useAxiosPrivate from '../../hooks/useAxiosPrivate';
import { useNavigate } from 'react-router-dom';

const UploadMovie = () => {
  const axiosPrivate = useAxiosPrivate();
  const navigate = useNavigate();

  const [title, setTitle] = useState('');
  const [description, setDescription] = useState('');
  const [genre, setGenre] = useState('');
  const [file, setFile] = useState(null);
  const [poster, setPoster] = useState(null);
  const [posterPreview, setPosterPreview] = useState(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState(null);

  const onFileChange = (e) => {
    setFile(e.target.files[0]);
  };

  const onPosterChange = (e) => {
    const file = e.target.files[0];
    setPoster(file);

    if (file) {
      const reader = new FileReader();
      reader.onloadend = () => {
        setPosterPreview(reader.result);
      };
      reader.readAsDataURL(file);
    }
  };

  const handleSubmit = async (e) => {
    e.preventDefault();
    if (!file) return setError('Please select a video file');

    setLoading(true);
    setError(null);
    try {
      const uploadReq = {
        title,
        description,
        genre,
        file_name: file.name,
        poster: poster ? 'upload' : '',
      };

      const { data } = await axiosPrivate.post('/movies/upload', uploadReq);
      const payload = data.data || data;
      const uploadUrl = payload.upload_url || payload.url;
      const movieID = payload.movie_id;
      const s3Key = payload.s3_key || payload.s3Key;
      const posterUploadUrl = payload.poster_upload_url;
      const posterS3Key = payload.poster_s3_key;

      if (!uploadUrl || !movieID) throw new Error('Invalid upload URL response');

      let posterS3KeyToSend = '';
      if (poster && posterUploadUrl) {
        const posterResponse = await fetch(posterUploadUrl, {
          method: 'PUT',
          headers: {
            'Content-Type': poster.type || 'image/jpeg',
          },
          body: poster,
          credentials: 'omit',
          referrerPolicy: 'no-referrer',
        });
        if (!posterResponse.ok) {
          throw new Error(`Poster upload failed: ${posterResponse.statusText}`);
        }
        posterS3KeyToSend = posterS3Key;
      }

      const videoResponse = await fetch(uploadUrl, {
        method: 'PUT',
        headers: {
          'Content-Type': file.type || 'application/octet-stream',
        },
        body: file,
        credentials: 'omit',
        referrerPolicy: 'no-referrer',
      });
      if (!videoResponse.ok) {
        throw new Error(`Video upload failed: ${videoResponse.statusText}`);
      }

      const confirmReq = {
        movie_id: movieID,
        s3_key: s3Key,
        poster_s3_key: posterS3KeyToSend,
      };

      await axiosPrivate.post('/movies/confirm-upload', confirmReq);

      navigate('/my-movies');
    } catch (err) {
      console.error(err);
      setError(err.message || 'Upload failed');
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="container mt-4">
      <h3>Upload Movie</h3>
      <form onSubmit={handleSubmit}>
        <div className="mb-3">
          <label className="form-label">Title</label>
          <input
            className="form-control"
            value={title}
            onChange={(e) => setTitle(e.target.value)}
            required
          />
        </div>
        <div className="mb-3">
          <label className="form-label">Description</label>
          <textarea
            className="form-control"
            value={description}
            onChange={(e) => setDescription(e.target.value)}
          />
        </div>
        <div className="mb-3">
          <label className="form-label">Genre</label>
          <input
            className="form-control"
            value={genre}
            onChange={(e) => setGenre(e.target.value)}
          />
        </div>
        <div className="mb-3">
          <label className="form-label">Poster Image (Optional)</label>
          <input
            className="form-control"
            type="file"
            accept="image/*"
            onChange={onPosterChange}
          />
          {posterPreview && (
            <div className="mt-2">
              <img
                src={posterPreview}
                alt="Poster Preview"
                style={{ maxWidth: '200px', maxHeight: '300px' }}
              />
            </div>
          )}
        </div>
        <div className="mb-3">
          <label className="form-label">Video File</label>
          <input
            className="form-control"
            type="file"
            accept="video/*"
            onChange={onFileChange}
            required
          />
        </div>
        {error && <div className="alert alert-danger">{error}</div>}
        <button
          className="btn btn-primary"
          type="submit"
          disabled={loading}
        >
          {loading ? 'Uploading...' : 'Upload'}
        </button>
      </form>
    </div>
  );
};

export default UploadMovie;

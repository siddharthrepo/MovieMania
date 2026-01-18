import Button from 'react-bootstrap/Button'
import { Link } from 'react-router-dom';
import {FontAwesomeIcon} from '@fortawesome/react-fontawesome';
import {faCirclePlay} from '@fortawesome/free-solid-svg-icons';
import "./Movie.css";
const Movie = ({movie,updateMovieReview}) => {
    // Determine if this is a user-uploaded movie or external (YouTube) movie
    const isUserUpload = movie.movie_id && !movie.youtube_id;
    const linkPath = isUserUpload 
        ? `/stream/video/${movie.movie_id}`
        : `/stream/${movie.youtube_id}`;
    
    // Use poster_path for external movies, poster for user uploads
    const posterImage = movie.poster_path || movie.poster;
    
    return (
        <div className="col-md-4 mb-4" key={movie._id}>
            <Link
                to={linkPath}
                style={{ textDecoration: 'none', color: 'inherit' }}
            >
            <div className="card h-100 shadow-sm movie-card">
                <div style={{position:"relative"}}>
                    <img src={posterImage} alt={movie.title} 
                        className="card-img-top"
                        style={{
                            objectFit: "contain",
                            height: "250px",
                            width: "100%"
                        }}
                    />
                    <span className="play-icon-overlay">
                            <FontAwesomeIcon icon={faCirclePlay} />
                    </span>
                </div>
                <div className = "card-body d-flex flex-column">
                    <h5 className ="card-title">{movie.title}</h5>
                    <p className="card-text mb-2">{movie.imdb_id}</p>
                </div>
                {movie.ranking?.ranking_name && (
                    <span className="badge bg-dark m-3 p-2" style={{fontSize:"1rem"}}>
                        {movie.ranking.ranking_name}
                    </span>
                )}
                  {updateMovieReview && (
                        <Button
                            variant="outline-info"
                            onClick={e => {
                                e.preventDefault();
                                updateMovieReview(movie.imdb_id);
                            }}
                            className="m-3"
                        >
                            Review
                        </Button>
                    )}
            </div>
            </Link>
        </div>
    )
}
export default Movie;
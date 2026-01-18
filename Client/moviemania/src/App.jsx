import { useState, useEffect } from 'react'
import './App.css'
import Home from './components/home/Home';
import Recommended from './components/recommended/Recommended';
import Review from './components/review/Review';
import Header from './components/header/Header';
import Register from './components/register/register';
import Login from './components/login/Login';
import Layout from './components/Layout';
import RequiredAuth from './components/RequiredAuth';
import axiosClient from './api/axiosConfig';
import useAuth from './hooks/useAuth';
import StreamMovie from './components/Stream/StreamMovie';
import UploadMovie from './components/upload/UploadMovie';

import {Route, Routes, useNavigate} from 'react-router-dom'

function App() {

  const navigate = useNavigate();
  const { auth, setAuth } = useAuth();

  
  const updateMovieReview = (imdb_id) => {
      navigate(`/review/${imdb_id}`);
  };
   
  const handleLogout = async () => {

        try {
            const response = await axiosClient.post("/logout",{user_id: auth.user_id});
            console.log(response.data);
            setAuth(null);
           // localStorage.removeItem('user');
            console.log('User logged out');

        } catch (error) {
            console.error('Error logging out:', error);
        } 

    };

  return (
    <>
      <Header handleLogout = {handleLogout}/>
      <Routes>
        <Route path="/" element={<Layout/>}>
          <Route index element={<Home updateMovieReview={updateMovieReview}/>}></Route>
          <Route path="register" element={<Register/>}></Route>
          <Route path="login" element={<Login/>}></Route>

          <Route element={<RequiredAuth/>}>
            <Route path="recommended" element={<Recommended/>}></Route>
            <Route path="review/:imdb_id" element={<Review/>}></Route>
            <Route path="stream/:yt_id" element={<StreamMovie/>}></Route>
            <Route path="upload" element={<UploadMovie/>}></Route>
          </Route>
          {/* public streaming route for uploaded videos */}
          <Route path="/stream/video/:video_id" element={<StreamMovie/>}></Route>
        </Route>
      </Routes>

    </>
  )
}

export default App
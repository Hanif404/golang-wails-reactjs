import React from 'react';
import {createRoot} from 'react-dom/client'
import './style.css'
import 'bootstrap/dist/css/bootstrap.min.css';
import { Routes, Route, HashRouter } from 'react-router-dom';
import Sidebar from './pages/components/sidebar';
import Home from './pages/home';
import Sync from './pages/sync';
import SyncDetail from './pages/sync-detail';
import Student from './pages/student';
import StudentForm from './pages/student-form';
import Login from './pages/login';

// document.addEventListener('contextmenu', function(event) {
//     event.preventDefault();
// });

const CommingSoon = () => {
    return (
        <div className="p-3">
            <h1>Comming Soon</h1>
        </div>
    )
}

const App = () => {
    const isLogin = localStorage.getItem('user') && 
    localStorage.getItem('user') != "" && 
    localStorage.getItem('expired') && 
    localStorage.getItem('expired') != "" && 
    Number(localStorage.getItem('expired')) > new Date().getTime();
    if(isLogin){
        return (
            <HashRouter>
                <Sidebar />
                <Routes>
                    <Route path="*" element={<Home />} />
                    <Route path="/student" element={<Student />} />
                    <Route path="/student/form" element={<StudentForm />} />
                    <Route path="/student/form/:id" element={<StudentForm />} />
                    <Route path="/teacher" element={<CommingSoon />} />
                    <Route path="/absensi" element={<CommingSoon />} />
                    <Route path="/kurikulum" element={<CommingSoon />} />
                    <Route path="/schedule" element={<CommingSoon />} />
                    <Route path="/student/payment" element={<CommingSoon />} />
                    <Route path="/teacher/payment" element={<CommingSoon />} />
                    <Route path="/inventory" element={<CommingSoon />} />
                    <Route path="/tahfidz" element={<CommingSoon />} />
                    <Route path="/konseling" element={<CommingSoon />} />
                    <Route path="/sync/upload" element={<Sync />} />
                    <Route path="/sync/upload/:id" element={<SyncDetail />} />
                </Routes>
            </HashRouter>
        )
    } else {
        localStorage.clear();
        return <Login />
    }
}

const container = document.getElementById('root')
const root = createRoot(container!)
root.render(
    <React.StrictMode>
        <App />
    </React.StrictMode>
)

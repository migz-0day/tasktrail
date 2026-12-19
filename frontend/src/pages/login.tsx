import { useState,type FormEvent } from "react";
import { Link } from "react-router-dom";

function Login(){
    const [email,setEmail] = useState("");
    const [password,setPassword] = useState("");
    const [showPass,setShowPass] = useState(false);
    const [msg,setMsg] = useState("");

    function handleSubmit(e:FormEvent<HTMLFormElement>){
        e.preventDefault();
        setMsg("login api missing")
    }

    return(
        <main className="login-page">
            <section className="login-card">
                <Link to="/" className="login-logo">
                <img src="/assets/tasktrail.svg" alt="Tasktrail"/>
                </Link>
                <div className="login-heading">
                    <h1>Welcome back</h1>
                    <p>Sign in to continue to tasktrail</p>
                </div>

                <form onSubmit={handleSubmit} className="login-form">
                    <div className="form-grp">
                        <label htmlFor="email">Email*</label>
                        <input id="email" type="email" value={email} 
                         onChange={(e)=> setEmail(e.target.value)} required /> 
                    </div>

                    <div className="form-grp">
                        <label htmlFor="password">Password*</label>
                        <div className="pass-wrapper">
                            <input id="password"  type={showPass ? "text" : "password"} value={password}
                            onChange={(e)=> setPassword(e.target.value)} required />

                            <button type="button" className="pass-toggle" onClick={()=>setShowPass(!showPass)}>
                                {showPass ? "Hide" : "show"}
                            </button>
                        </div>
                    </div>

                    <div className="login-options">
                        <label className="remember-option">
                            <input type="checkbox"/>
                            <span>remember me</span>
                        </label>

                        <span className="forgot-pass">forgot password</span>
                    </div>
                        <button type="submit" className="login-btn">Sign in</button>

                        {msg && (<p className="login-msg" role="status">{msg}</p>)}
                </form>

                <p className="register-txt">don't have an account?{" "}<Link to="/register">create one</Link></p>

            </section>
        </main>
    );
}

export default Login;
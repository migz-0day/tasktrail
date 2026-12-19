import { useState,type FormEvent } from "react";
import { Link } from "react-router-dom";

function Register(){
    const [name,setName] = useState("");
    const [email,setEmail] = useState("");
    const [password,setPassword] = useState("");
    const [confirmPass,setConfirmPass] = useState("");
    const [showPass,setShowPass] = useState(false);
    const [error,setError] = useState("");
    const [msg,setMsg] = useState("");
    
    function handleSubmit(e:FormEvent<HTMLFormElement>){
        e.preventDefault();

        setError("");
        setMsg("");

        if(password !== confirmPass){
            setError("your passwords do not match")
            return
        }

        if(password.length < 8){
            setError("password must contain atleast 8 characters")
            return;
        }
        setMsg("server not found")

    }

    return(
        <main className="register-page">
            <section className="register-card">
                <Link to="/" className="login-logo">
                  <img src="/assets/tasktrail.svg" alt="Tasktrail"/>
                </Link>

                <div className="reg-heading">
                 <h1>Create your account</h1>
                 <p>get your projects organised with tasktrail</p>
                </div>

                <form onSubmit={handleSubmit} className="reg-form">
                    <div className="form-grp">
                        <label htmlFor="name">Full name*</label>
                        <input id="name" type="text" value={name} 
                          onChange={(e)=> setName(e.target.value)} autoComplete="name" required/>
                    </div>
                    <div className="form-grp">
                        <label htmlFor="reg-email">Email*</label>
                        <input id="reg-name" type="email" value={email}
                          onChange={(e)=>setEmail(e.target.value)} autoComplete="email" required />
                    </div>

                    <div className="form-grp">
                        <label htmlFor="reg-password">password*</label>
                        <input id="reg-password" type={showPass ? "text" : "password"} value={password}
                         onChange={(e)=> setPassword(e.target.value)} autoCapitalize="new-password" minLength={8} required/>
                    </div>

                    <div className="form-grp">
                        <label htmlFor="confirm-pass">confirm password*</label>
                        <input id="confirm-pass" type={showPass ? "text" : "password" } value={confirmPass}
                         onChange={(e)=>setConfirmPass(e.target.value)} autoComplete="new-password" required />
                    </div>

                    <label htmlFor="remember-option" >
                        <input type="checkbox" checked={showPass} onChange={(e)=> setShowPass(e.target.checked)}/>
                        show password
                    </label>

                    {error &&( <p className="reg-error" role="alert">{error}</p>)}

                    {msg && ( <p className="reg-msg" role="status">{msg}</p>)}

                    <button type="submit" className="login-btn">create account</button>
                </form>

                <p className="register-text">already have an account?{" "} 
                  <Link to={"/login"}>sign in</Link>
                </p>


            </section>
        </main>
    );
}

export default Register;

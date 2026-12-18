import { Link } from "react-router-dom";

function Intro(){
    return(
        <main className="intro-page">
            <header className="intro-header">
                <Link to="/" className="logo">Tasktail</Link>

                <nav>
                    <Link to="/login">Log in</Link>
                    <Link to="/register">Get started</Link>
                </nav>
            </header>

            <section className="intro-hero">
                <p className="eyebrow">make projects with tasktail</p>
                <h1>plan and track your<br /><span> progress </span></h1>

                <p className="hero-desc">
                    A workplace to arganise your projects in one place and track it.
                </p>
                <div className="hero-actions">
                    <Link to="/register" className="pri-btn">Get started</Link>
                    <Link to="/login" className="sec-btn">already have an account</Link>
                </div>
            </section>

        </main>
    );
}

export default Intro;

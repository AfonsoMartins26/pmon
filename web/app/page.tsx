import Nav from "@/components/Nav";
import Hero from "@/components/Hero";
import Tutorial from "@/components/Tutorial";
import Keys from "@/components/Keys";
import Inside from "@/components/Inside";
import Install from "@/components/Install";
import Footer from "@/components/Footer";

export default function Page() {
  return (
    <>
      <Nav />
      <Hero />
      <Tutorial />
      <div className="wrap"><div className="rule" /></div>
      <Keys />
      <div className="wrap"><div className="rule" /></div>
      <Inside />
      <div className="wrap"><div className="rule" /></div>
      <Install />
      <Footer />
    </>
  );
}

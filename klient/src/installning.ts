// Det Ormdjupet ger grunden innan något annat: spelets namn, reläerna och de
// svenska texterna att visa tills kvällens egna har kommit (natet.json,
// spelarsidan.json och vardsidan.json i data/).
import natet from "../../data/natet.json";
import { stallIn } from "./grund/natet";

export const app = "djupet";
export const relaer: string[] = natet.natet.relaer;

stallIn({ app, relaer });

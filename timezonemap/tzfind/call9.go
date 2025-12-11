package tzfind

import "gotimezone/timezonemap/tzpolygon"

func call9(lat, lng float64) int {
	if lat < 0.627796 {
		if lng < -61.358472 {
			if lat < -3.360249 {
				return 138
			} else if lng < -63.989208 {
				return 138
			} else if lat < -1.366227 {
				if tzpolygon.Poly[619].Contains(lat, lng) {
					return 79
				} else {
					return 138
				}
			} else if lng < -62.673840 {
				return 138
			} else if lat < -0.369216 {
				if tzpolygon.Poly[620].Contains(lat, lng) {
					return 79
				} else {
					return 138
				}
			} else {
				if tzpolygon.Poly[621].Contains(lat, lng) {
					return 138
				} else {
					return 79
				}
			}
		} else if lat < -3.360249 {
			if tzpolygon.Poly[622].Contains(lat, lng) {
				return 176
			} else {
				return 138
			}
		} else if lng < -58.727736 {
			if lat < -1.366227 {
				return 138
			} else if lng < -60.043104 {
				if lat < -0.369216 {
					if tzpolygon.Poly[623].Contains(lat, lng) {
						return 79
					} else {
						return 138
					}
				} else {
					if tzpolygon.Poly[624].Contains(lat, lng) {
						return 138
					} else {
						return 79
					}
				}
			} else {
				if tzpolygon.Poly[625].Contains(lat, lng) {
					return 79
				}
				if tzpolygon.Poly[626].Contains(lat, lng) {
					return 176
				}
				if tzpolygon.Poly[627].Contains(lat, lng) {
					return 176
				}
				if tzpolygon.Poly[628].Contains(lat, lng) {
					return 176
				} else {
					return 138
				}
			}
		} else if lat < -1.366227 {
			if lng < -57.412368 {
				if tzpolygon.Poly[629].Contains(lat, lng) {
					return 176
				} else {
					return 138
				}
			} else {
				if tzpolygon.Poly[630].Contains(lat, lng) {
					return 138
				} else {
					return 176
				}
			}
		} else {
			if tzpolygon.Poly[631].Contains(lat, lng) {
				return 138
			}
			if tzpolygon.Poly[632].Contains(lat, lng) {
				return 138
			}
			if tzpolygon.Poly[633].Contains(lat, lng) {
				return 138
			} else {
				return 176
			}
		}
	} else if lng < -61.358472 {
		if lat < 4.615840 {
			if lng < -63.989208 {
				if lat < 2.621818 {
					if lng < -65.304576 {
						if tzpolygon.Poly[634].Contains(lat, lng) {
							return 138
						} else {
							return 85
						}
					} else if lat < 1.624807 {
						if tzpolygon.Poly[635].Contains(lat, lng) {
							return 138
						} else {
							return 85
						}
					} else {
						if tzpolygon.Poly[636].Contains(lat, lng) {
							return 79
						}
						if tzpolygon.Poly[637].Contains(lat, lng) {
							return 138
						} else {
							return 85
						}
					}
				} else {
					if tzpolygon.Poly[638].Contains(lat, lng) {
						return 79
					}
					if tzpolygon.Poly[639].Contains(lat, lng) {
						return 79
					}
					if tzpolygon.Poly[640].Contains(lat, lng) {
						return 79
					} else {
						return 85
					}
				}
			} else if lat < 2.621818 {
				if lng < -62.673840 {
					if lat < 1.624807 {
						if tzpolygon.Poly[641].Contains(lat, lng) {
							return 79
						} else {
							return 138
						}
					} else if lng < -63.331524 {
						if tzpolygon.Poly[642].Contains(lat, lng) {
							return 79
						}
						if tzpolygon.Poly[643].Contains(lat, lng) {
							return 138
						} else {
							return 85
						}
					} else {
						if tzpolygon.Poly[644].Contains(lat, lng) {
							return 138
						} else {
							return 79
						}
					}
				} else {
					if tzpolygon.Poly[645].Contains(lat, lng) {
						return 138
					} else {
						return 79
					}
				}
			} else if lng < -62.673840 {
				if lat < 3.618829 {
					if tzpolygon.Poly[646].Contains(lat, lng) {
						return 85
					}
					if tzpolygon.Poly[647].Contains(lat, lng) {
						return 85
					}
					if tzpolygon.Poly[648].Contains(lat, lng) {
						return 85
					} else {
						return 79
					}
				} else {
					if tzpolygon.Poly[649].Contains(lat, lng) {
						return 85
					} else {
						return 79
					}
				}
			} else {
				if tzpolygon.Poly[650].Contains(lat, lng) {
					return 85
				} else {
					return 79
				}
			}
		} else {
			if tzpolygon.Poly[651].Contains(lat, lng) {
				return 113
			} else {
				return 85
			}
		}
	} else if lat < 4.615840 {
		if lng < -58.727736 {
			if lat < 2.621818 {
				if lng < -60.043104 {
					return 79
				} else if lat < 1.624807 {
					if tzpolygon.Poly[652].Contains(lat, lng) {
						return 113
					}
					if tzpolygon.Poly[653].Contains(lat, lng) {
						return 176
					} else {
						return 79
					}
				} else {
					if tzpolygon.Poly[654].Contains(lat, lng) {
						return 113
					} else {
						return 79
					}
				}
			} else if lng < -60.043104 {
				if tzpolygon.Poly[655].Contains(lat, lng) {
					return 85
				}
				if tzpolygon.Poly[656].Contains(lat, lng) {
					return 113
				} else {
					return 79
				}
			} else if lat < 3.618829 {
				if tzpolygon.Poly[657].Contains(lat, lng) {
					return 113
				} else {
					return 79
				}
			} else {
				if tzpolygon.Poly[658].Contains(lat, lng) {
					return 79
				} else {
					return 113
				}
			}
		} else if lat < 2.621818 {
			if lng < -57.412368 {
				if tzpolygon.Poly[659].Contains(lat, lng) {
					return 113
				} else {
					return 176
				}
			} else if lat < 1.624807 {
				return 176
			} else if lng < -56.754684 {
				if tzpolygon.Poly[660].Contains(lat, lng) {
					return 163
				}
				if tzpolygon.Poly[661].Contains(lat, lng) {
					return 176
				} else {
					return 113
				}
			} else {
				if tzpolygon.Poly[662].Contains(lat, lng) {
					return 113
				}
				if tzpolygon.Poly[663].Contains(lat, lng) {
					return 163
				} else {
					return 176
				}
			}
		} else {
			if tzpolygon.Poly[664].Contains(lat, lng) {
				return 163
			} else {
				return 113
			}
		}
	} else if lng < -58.727736 {
		if lat < 6.609862 {
			if lng < -60.043104 {
				if lat < 5.612851 {
					if tzpolygon.Poly[665].Contains(lat, lng) {
						return 85
					}
					if tzpolygon.Poly[666].Contains(lat, lng) {
						return 113
					}
					if tzpolygon.Poly[667].Contains(lat, lng) {
						return 113
					} else {
						return 79
					}
				} else {
					if tzpolygon.Poly[668].Contains(lat, lng) {
						return 113
					} else {
						return 85
					}
				}
			} else {
				if tzpolygon.Poly[669].Contains(lat, lng) {
					return 79
				} else {
					return 113
				}
			}
		} else if lng < -60.043104 {
			if lat < 7.606873 {
				if tzpolygon.Poly[670].Contains(lat, lng) {
					return 85
				} else {
					return 113
				}
			} else {
				if tzpolygon.Poly[671].Contains(lat, lng) {
					return 113
				} else {
					return 85
				}
			}
		} else {
			if tzpolygon.Poly[672].Contains(lat, lng) {
				return 85
			} else {
				return 113
			}
		}
	} else {
		if tzpolygon.Poly[673].Contains(lat, lng) {
			return 163
		} else {
			return 113
		}
	}
}

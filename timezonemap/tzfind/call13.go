package tzfind

import "gotimezone/timezonemap/tzpolygon"

func call13(lat, lng float64) int {
	if lat < -15.609703 {
		if lng < 29.455710 {
			if lat < -28.570615 {
				if lng < 16.475659 {
					if tzpolygon.Poly[862].Contains(lat, lng) {
						return 52
					} else {
						return 25
					}
				} else if lng < 19.544312 {
					if tzpolygon.Poly[863].Contains(lat, lng) {
						return 52
					} else {
						return 25
					}
				} else {
					if tzpolygon.Poly[864].Contains(lat, lng) {
						return 25
					} else {
						return 39
					}
				}
			} else if lng < 17.410000 {
				if lat < -28.032820 {
					if lng < 17.080560 {
						if tzpolygon.Poly[865].Contains(lat, lng) {
							return 25
						} else {
							return 52
						}
					} else if lat < -28.399580 {
						if tzpolygon.Poly[866].Contains(lat, lng) {
							return 52
						} else {
							return 25
						}
					} else {
						if tzpolygon.Poly[867].Contains(lat, lng) {
							return 52
						} else {
							return 25
						}
					}
				} else {
					if tzpolygon.Poly[868].Contains(lat, lng) {
						return 34
					} else {
						return 52
					}
				}
			} else if lat < -22.090159 {
				if lng < 23.432855 {
					if lat < -25.330387 {
						if lng < 20.421428 {
							if tzpolygon.Poly[869].Contains(lat, lng) {
								return 25
							} else {
								return 52
							}
						} else if lat < -26.950501 {
							return 25
						} else if lng < 21.927141 {
							if lat < -26.140444 {
								if tzpolygon.Poly[870].Contains(lat, lng) {
									return 23
								} else {
									return 25
								}
							} else {
								if tzpolygon.Poly[871].Contains(lat, lng) {
									return 25
								} else {
									return 23
								}
							}
						} else {
							if tzpolygon.Poly[872].Contains(lat, lng) {
								return 23
							}
							if tzpolygon.Poly[873].Contains(lat, lng) {
								return 23
							} else {
								return 25
							}
						}
					} else {
						if tzpolygon.Poly[874].Contains(lat, lng) {
							return 25
						}
						if tzpolygon.Poly[875].Contains(lat, lng) {
							return 25
						}
						if tzpolygon.Poly[876].Contains(lat, lng) {
							return 25
						}
						if tzpolygon.Poly[877].Contains(lat, lng) {
							return 52
						} else {
							return 23
						}
					}
				} else if lat < -25.330387 {
					if tzpolygon.Poly[878].Contains(lat, lng) {
						return 23
					} else {
						return 25
					}
				} else if lng < 26.444282 {
					if tzpolygon.Poly[879].Contains(lat, lng) {
						return 25
					}
					if tzpolygon.Poly[880].Contains(lat, lng) {
						return 25
					} else {
						return 23
					}
				} else if lat < -23.710273 {
					if tzpolygon.Poly[881].Contains(lat, lng) {
						return 23
					} else {
						return 25
					}
				} else if lng < 27.949996 {
					if tzpolygon.Poly[882].Contains(lat, lng) {
						return 25
					} else {
						return 23
					}
				} else {
					if tzpolygon.Poly[883].Contains(lat, lng) {
						return 23
					}
					if tzpolygon.Poly[884].Contains(lat, lng) {
						return 24
					} else {
						return 25
					}
				}
			} else if lng < 23.432855 {
				if lat < -18.849931 {
					if tzpolygon.Poly[885].Contains(lat, lng) {
						return 52
					} else {
						return 23
					}
				} else if lng < 20.421428 {
					if tzpolygon.Poly[886].Contains(lat, lng) {
						return 52
					} else {
						return 34
					}
				} else if lat < -17.229817 {
					if tzpolygon.Poly[887].Contains(lat, lng) {
						return 23
					}
					if tzpolygon.Poly[888].Contains(lat, lng) {
						return 36
					}
					if tzpolygon.Poly[889].Contains(lat, lng) {
						return 52
					} else {
						return 34
					}
				} else {
					if tzpolygon.Poly[890].Contains(lat, lng) {
						return 36
					} else {
						return 34
					}
				}
			} else if lat < -18.849931 {
				if lng < 26.444282 {
					if tzpolygon.Poly[891].Contains(lat, lng) {
						return 24
					} else {
						return 23
					}
				} else {
					if tzpolygon.Poly[892].Contains(lat, lng) {
						return 23
					} else {
						return 24
					}
				}
			} else if lng < 26.444282 {
				if lat < -17.229817 {
					if lng < 24.938569 {
						if lat < -18.039874 {
							if tzpolygon.Poly[893].Contains(lat, lng) {
								return 52
							}
							if tzpolygon.Poly[894].Contains(lat, lng) {
								return 52
							} else {
								return 23
							}
						} else {
							if tzpolygon.Poly[895].Contains(lat, lng) {
								return 23
							}
							if tzpolygon.Poly[896].Contains(lat, lng) {
								return 23
							}
							if tzpolygon.Poly[897].Contains(lat, lng) {
								return 34
							}
							if tzpolygon.Poly[898].Contains(lat, lng) {
								return 36
							} else {
								return 52
							}
						}
					} else if lat < -18.039874 {
						if tzpolygon.Poly[899].Contains(lat, lng) {
							return 24
						} else {
							return 23
						}
					} else if lng < 25.691426 {
						if tzpolygon.Poly[900].Contains(lat, lng) {
							return 23
						}
						if tzpolygon.Poly[901].Contains(lat, lng) {
							return 24
						}
						if tzpolygon.Poly[902].Contains(lat, lng) {
							return 36
						} else {
							return 52
						}
					} else {
						if tzpolygon.Poly[903].Contains(lat, lng) {
							return 36
						} else {
							return 24
						}
					}
				} else {
					return 36
				}
			} else {
				if tzpolygon.Poly[904].Contains(lat, lng) {
					return 36
				} else {
					return 24
				}
			}
		} else if lng < 33.102357 {
			if lat < -23.805513 {
				if tzpolygon.Poly[905].Contains(lat, lng) {
					return 38
				}
				if tzpolygon.Poly[906].Contains(lat, lng) {
					return 40
				} else {
					return 25
				}
			} else if lat < -19.707608 {
				if lat < -21.756560 {
					if tzpolygon.Poly[907].Contains(lat, lng) {
						return 24
					}
					if tzpolygon.Poly[908].Contains(lat, lng) {
						return 38
					} else {
						return 25
					}
				} else {
					if tzpolygon.Poly[909].Contains(lat, lng) {
						return 38
					} else {
						return 24
					}
				}
			} else if lat < -17.658655 {
				if tzpolygon.Poly[910].Contains(lat, lng) {
					return 38
				} else {
					return 24
				}
			} else if lng < 31.279033 {
				if tzpolygon.Poly[911].Contains(lat, lng) {
					return 36
				}
				if tzpolygon.Poly[912].Contains(lat, lng) {
					return 38
				} else {
					return 24
				}
			} else {
				if tzpolygon.Poly[913].Contains(lat, lng) {
					return 24
				} else {
					return 38
				}
			}
		} else if lat < -21.265323 {
			return 38
		} else if lng < 36.664969 {
			if lat < -18.437513 {
				return 38
			} else if lng < 34.883663 {
				if tzpolygon.Poly[914].Contains(lat, lng) {
					return 10
				} else {
					return 38
				}
			} else {
				if tzpolygon.Poly[915].Contains(lat, lng) {
					return 10
				} else {
					return 38
				}
			}
		} else {
			return 38
		}
	} else if lng < 24.087886 {
		if lat < -11.404498 {
			if tzpolygon.Poly[916].Contains(lat, lng) {
				return 36
			} else {
				return 34
			}
		} else if lng < 17.967785 {
			if lat < -8.276794 {
				return 34
			} else if lng < 14.907735 {
				if tzpolygon.Poly[917].Contains(lat, lng) {
					return 30
				} else {
					return 34
				}
			} else if lat < -6.712941 {
				if tzpolygon.Poly[918].Contains(lat, lng) {
					return 30
				} else {
					return 34
				}
			} else {
				if tzpolygon.Poly[919].Contains(lat, lng) {
					return 34
				} else {
					return 30
				}
			}
		} else if lat < -8.276794 {
			if lng < 21.027836 {
				return 34
			} else if lat < -9.840646 {
				if lng < 22.557861 {
					if tzpolygon.Poly[920].Contains(lat, lng) {
						return 35
					} else {
						return 34
					}
				} else {
					if tzpolygon.Poly[921].Contains(lat, lng) {
						return 35
					}
					if tzpolygon.Poly[922].Contains(lat, lng) {
						return 36
					} else {
						return 34
					}
				}
			} else {
				if tzpolygon.Poly[923].Contains(lat, lng) {
					return 35
				} else {
					return 34
				}
			}
		} else if lng < 21.027836 {
			if lat < -6.712941 {
				if tzpolygon.Poly[924].Contains(lat, lng) {
					return 30
				}
				if tzpolygon.Poly[925].Contains(lat, lng) {
					return 35
				} else {
					return 34
				}
			} else {
				if tzpolygon.Poly[926].Contains(lat, lng) {
					return 35
				} else {
					return 30
				}
			}
		} else {
			if tzpolygon.Poly[927].Contains(lat, lng) {
				return 34
			} else {
				return 35
			}
		}
	} else if lng < 33.701099 {
		if lat < -13.998540 {
			if lng < 33.239352 {
				if tzpolygon.Poly[928].Contains(lat, lng) {
					return 10
				}
				if tzpolygon.Poly[929].Contains(lat, lng) {
					return 10
				}
				if tzpolygon.Poly[930].Contains(lat, lng) {
					return 38
				} else {
					return 36
				}
			} else {
				if tzpolygon.Poly[931].Contains(lat, lng) {
					return 10
				} else {
					return 38
				}
			}
		} else if lng < 30.792749 {
			if lat < -8.271282 {
				if lng < 27.440317 {
					if lat < -11.134911 {
						if lng < 25.764102 {
							if tzpolygon.Poly[932].Contains(lat, lng) {
								return 35
							} else {
								return 36
							}
						} else {
							if tzpolygon.Poly[933].Contains(lat, lng) {
								return 36
							} else {
								return 35
							}
						}
					} else {
						if tzpolygon.Poly[934].Contains(lat, lng) {
							return 36
						} else {
							return 35
						}
					}
				} else if lat < -11.134911 {
					if lng < 29.116533 {
						if lat < -12.566726 {
							if tzpolygon.Poly[935].Contains(lat, lng) {
								return 35
							} else {
								return 36
							}
						} else if lng < 28.278425 {
							if tzpolygon.Poly[936].Contains(lat, lng) {
								return 36
							} else {
								return 35
							}
						} else {
							if tzpolygon.Poly[937].Contains(lat, lng) {
								return 36
							}
							if tzpolygon.Poly[938].Contains(lat, lng) {
								return 36
							} else {
								return 35
							}
						}
					} else {
						if tzpolygon.Poly[939].Contains(lat, lng) {
							return 35
						} else {
							return 36
						}
					}
				} else {
					if tzpolygon.Poly[940].Contains(lat, lng) {
						return 36
					} else {
						return 35
					}
				}
			} else {
				if tzpolygon.Poly[941].Contains(lat, lng) {
					return 18
				} else {
					return 35
				}
			}
		} else if lat < -9.573815 {
			if lat < -11.786177 {
				if tzpolygon.Poly[942].Contains(lat, lng) {
					return 36
				}
				if tzpolygon.Poly[943].Contains(lat, lng) {
					return 36
				} else {
					return 10
				}
			} else {
				if tzpolygon.Poly[944].Contains(lat, lng) {
					return 18
				}
				if tzpolygon.Poly[945].Contains(lat, lng) {
					return 36
				} else {
					return 10
				}
			}
		} else {
			if tzpolygon.Poly[946].Contains(lat, lng) {
				return 10
			}
			if tzpolygon.Poly[947].Contains(lat, lng) {
				return 36
			} else {
				return 18
			}
		}
	} else if lat < -14.386368 {
		if lng < 34.358479 {
			if tzpolygon.Poly[948].Contains(lat, lng) {
				return 10
			} else {
				return 38
			}
		} else if lng < 34.622374 {
			if lat < -15.002667 {
				if tzpolygon.Poly[949].Contains(lat, lng) {
					return 38
				} else {
					return 10
				}
			} else {
				if tzpolygon.Poly[950].Contains(lat, lng) {
					return 10
				} else {
					return 38
				}
			}
		} else {
			if tzpolygon.Poly[951].Contains(lat, lng) {
				return 38
			} else {
				return 10
			}
		}
	} else if lat < -9.767729 {
		if lng < 36.964340 {
			if lat < -12.077048 {
				if tzpolygon.Poly[952].Contains(lat, lng) {
					return 38
				} else {
					return 10
				}
			} else if lng < 35.332719 {
				if tzpolygon.Poly[953].Contains(lat, lng) {
					return 18
				}
				if tzpolygon.Poly[954].Contains(lat, lng) {
					return 38
				} else {
					return 10
				}
			} else {
				if tzpolygon.Poly[955].Contains(lat, lng) {
					return 38
				} else {
					return 18
				}
			}
		} else {
			if tzpolygon.Poly[956].Contains(lat, lng) {
				return 38
			} else {
				return 18
			}
		}
	} else {
		if tzpolygon.Poly[957].Contains(lat, lng) {
			return 10
		} else {
			return 18
		}
	}
}

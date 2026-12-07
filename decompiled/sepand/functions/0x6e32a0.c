// rea decompile_all
// name: main.writeStatus
// address: 0x6e32a0
// body: available
// range: 0x6e32a0-0x6e3557 inclusive
// range: 0x6e3570-0x6e3598 inclusive
// non_contiguous: true
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


/* WARNING: Variable defined which should be unmapped: ~r0.len_1 */
/* WARNING: Variable defined which should be unmapped: ~r0.cap */

void main_writeStatus(string path,map_string_interface___ s,error ~r0)

{
  __uint8 b;
  string ~r0_00;
  string pattern;
  string newname;
  __encoding_json_internal_jsonopts_Options opts;
  error err;
  error ~r1;
  error ~r0_01;
  __uint8 out;
  error err_00;
  int n;
  undefined8 *extraout_RAX;
  os_File *~r0_02;
  os_File *f;
  int extraout_RAX_00;
  int iVar1;
  int extraout_RAX_01;
  int in_RBX;
  int extraout_RBX;
  int extraout_RBX_00;
  int extraout_RBX_01;
  void *~r0_03;
  int unaff_R14;
  interface___ in_stack_ffffffffffffff48;
  uint8 *in_stack_ffffffffffffff58;
  internal_abi_ITab *in_stack_ffffffffffffff60;
  void *in_stack_ffffffffffffff68;
  uint7 in_stack_ffffffffffffff70;
  undefined1 uVar2;
  int ~r0_len_1;
  int ~r0_len;
  int ~r0_cap;
  uintptr err_itab;
  uint8 *~r0_ptr_1;
  uint8 *~r0_ptr;
  error ~r0_local;
  uint8 *err_data;
  code *local_38;
  uint8 *local_30;
  int local_28;
  undefined **local_20;
  encoding_json_internal_jsonopts_Struct *local_18;
  code **local_10;
  
                    /* Unresolved local var: os.File * f@[???]
                       Unresolved local var: []uint8 b@[???]
                       Unresolved local var: error err@[???]
                       Unresolved local var: string name@[???]
                       Unresolved local var: error closeErr@[???] */
  while (&local_38 <= *(code ***)(unaff_R14 + 0x10)) {
    runtime_morestack_noctxt();
  }
  uVar2 = 0;
  if (in_RBX == 0) {
    return;
  }
  local_20 = &PTR_DAT_00ad1178;
  local_18 = &encoding_json_internal_jsonopts_DefaultOptionsV1;
  opts.len = (int)in_stack_ffffffffffffff60;
  opts.array = (encoding_json_internal_jsonopts_Options *)in_stack_ffffffffffffff58;
  opts.cap = (int)in_stack_ffffffffffffff68;
  out.len = ~r0_len_1;
  out.array = (uint8 *)(uint)in_stack_ffffffffffffff70;
  out.cap = ~r0_len;
  err_00.data = (void *)err_itab;
  err_00.tab = (internal_abi_ITab *)~r0_cap;
  encoding_json_v2_Marshal(in_stack_ffffffffffffff48,opts,out,err_00);
  if ((~r0_03 != (void *)0x0) || (0x10000 < extraout_RBX)) {
    runtime_mallocgcSmallScanNoHeaderSC2(0x10,(internal_abi_Type *)&DAT_00a95380,true,~r0_03);
    extraout_RAX[1] = 0x14;
    *extraout_RAX =
         "status exceeds boundtime: invalid number/usr/share/zoneinfo/flag: help requestedinvalid DNS responseunexpected network: httplaxcontentlengthinvalid header valueRequest URI Too LongUnprocessable EntityInsufficient Storagemalformed ELF binaryinvalid request codebad font file formatconnection timed outis a named type filekey has been revokedstopped (tty output)urgent I/O conditionmissing IPv6 addressunexpected characternegative Prefix bitsinvalid write resultfloating point errorGC sweep terminationResetDebugLog (test)chan send (nil chan)flushing proc cachesSIGALRM: alarm clockSIGTERM: termination__vdso_clock_gettimeclose of nil channelinconsistent lockedmnotetsleep not on g0bad system page size to unallocated span/gc/scan/stack:bytes/gc/scan/total:bytes/gc/heap/frees:bytes/gc/gomemlimit:bytesp mcache not flushed markroot jobs done\npacer: assist ratio=workbuf is not emptybad use of bucket.mpbad use of bucket.bpruntime: totalAlloc=runtime: double waitpreempt off reason: \" set to old value \"forcegc: phase errorgopark: bad g statusgo of nil func valueselectgo: bad wakeupsemaRoot rotateRightreflect.makeFuncStubtrace: out of memorywirep: already in gounknown PSK identitycertificate requiredcipher_suites kdf_idjson: Unmarshal(nil)json: Unmarshal(nil json: error calling reflect.Value.IsZeroreflect.Value.SetInt37252902984619140625header line too longpad length too largehttp2: stream closedMAX_HEADER_LIST_SIZEconnection error: %sframe_settings_mod_6No space found in %qconn_close_lost_pingsettings_big_or_dupsinvalid use of queueflate: closed writerx509usefallbackrootsgetCert can\'t be nilinvalid UTF-8 stringx509: malformed spkiunsupported KDF %04xinvalid integer typeUnmarshalJSON methodUnmarshalText methodnumber has no digitsbad karatsuba lengthasn1: syntax error: sha3: Sum after Readnative_tun_read_batchpriority_queue_age_msinvalid carrier countinvalid carrier tuplereflect.Value.Complextime zone offset hourunsupported operationflag %q begins with -%s flag redefined: %ssingle-request-reopenparsenetlinkrouteattrfeature not suppo..." /* TRUNCATED STRING LITERAL */
    ;
    return;
  }
  ~r0_00.len = (int)in_stack_ffffffffffffff60;
  ~r0_00.str = in_stack_ffffffffffffff58;
  internal_filepathlite_Dir((string)in_stack_ffffffffffffff48,~r0_00);
  pattern.len = (int)in_stack_ffffffffffffff60;
  pattern.str = in_stack_ffffffffffffff58;
  ~r1.data._0_7_ = in_stack_ffffffffffffff70;
  ~r1.tab = in_stack_ffffffffffffff68;
  ~r1.data._7_1_ = uVar2;
  os_CreateTemp((string)in_stack_ffffffffffffff48,pattern,~r0_02,~r1);
  if (extraout_RBX_00 != 0) {
    return;
  }
  local_30 = (f->file->name).str;
  local_28 = (f->file->name).len;
  local_38 = main_writeStatus_deferwrap1;
  local_10 = &local_38;
  uVar2 = 1;
  os___File__chmod(f,0x180,(error)in_stack_ffffffffffffff48);
  iVar1 = extraout_RAX_00;
  if (extraout_RAX_00 == 0) {
    b.cap = (int)in_stack_ffffffffffffff58;
    b.array = (uint8 *)in_stack_ffffffffffffff48._type;
    b.len = (int)in_stack_ffffffffffffff48.data;
    err.data = in_stack_ffffffffffffff68;
    err.tab = in_stack_ffffffffffffff60;
    os___File__Write(f,b,n,err);
    iVar1 = extraout_RBX_01;
  }
  os___file__close(f->file,(error)in_stack_ffffffffffffff48);
  if (iVar1 != 0) {
    (**local_10)();
    return;
  }
  if (extraout_RAX_01 == 0) {
    newname.len = (int)in_stack_ffffffffffffff60;
    newname.str = in_stack_ffffffffffffff58;
    ~r0_01.data._0_7_ = in_stack_ffffffffffffff70;
    ~r0_01.tab = in_stack_ffffffffffffff68;
    ~r0_01.data._7_1_ = uVar2;
    os_rename((string)in_stack_ffffffffffffff48,newname,~r0_01);
    (**local_10)();
    return;
  }
  (**local_10)();
  return;
}


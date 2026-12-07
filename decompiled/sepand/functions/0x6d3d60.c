// rea decompile_all
// name: main.TunConfig.readHello
// address: 0x6d3d60
// body: available
// range: 0x6d3d60-0x6d3f6c inclusive
// non_contiguous: false
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


/* WARNING: Variable defined which should be unmapped: ready.len */
/* WARNING: Variable defined which should be unmapped: ready.ptr */

void main_TunConfig_readHello(main_TunConfig c,io_Reader input,int ~r0,error ~r1)

{
  uint8 *puVar1;
  main_TunConfig c_00;
  __uint8 buf;
  __uint8 ~r0_00;
  __uint8 ~r1_00;
  main_poolSizeChoice *pmVar2;
  main_TunConfig *pmVar3;
  char extraout_AL;
  void *extraout_RAX;
  undefined8 *extraout_RAX_00;
  main_poolSizeChoice *pmVar4;
  main_TunConfig *pmVar5;
  main_bulkCarrierChoice mVar6;
  main_poolSizeChoice mVar7;
  sdword sVar8;
  int in_RBX;
  int extraout_RBX;
  int extraout_RBX_00;
  int unaff_RBP;
  void *~r0_01;
  void *extraout_RDI;
  void *~r0_02;
  int unaff_R14;
  main_poolSizeChoice amStackY_508 [128];
  io_Reader in_stack_fffffffffffffef8;
  error in_stack_ffffffffffffff08;
  int in_stack_ffffffffffffff18;
  error in_stack_ffffffffffffff20;
  undefined1 in_stack_ffffffffffffff30 [160];
  undefined8 uStack_30;
  int ready_len;
  int hello_len;
  uint8 *ready_ptr;
  undefined8 local_10;
  
                    /* Unresolved local var: []uint8 ready@[???]
                       Unresolved local var: []uint8 hello@[???] */
  while (amStackY_508 + 0x90 <= *(main_poolSizeChoice **)(unaff_R14 + 0x10)) {
    runtime_morestack_noctxt();
  }
  if (c.Connections == 0) {
    main_readPacketHello(in_stack_fffffffffffffef8,~r0,in_RBX,in_stack_ffffffffffffff08);
    return;
  }
  sVar8 = 3;
  pmVar2 = amStackY_508 + 0x80;
  pmVar3 = &c;
  do {
    pmVar5 = pmVar3;
    pmVar4 = pmVar2;
    mVar7 = pmVar5->BulkCarriers;
    *pmVar4 = pmVar5->Connections;
    pmVar4[1] = mVar7;
    mVar7 = pmVar5->PriorityQueueBytes;
    pmVar4[2] = *(main_poolSizeChoice *)&pmVar5->NativeTunReadBatch;
    pmVar4[3] = mVar7;
    mVar7 = *(main_poolSizeChoice *)&pmVar5->AdaptiveQueueShrink;
    pmVar4[4] = pmVar5->PriorityQueueAgeMS;
    pmVar4[5] = mVar7;
    mVar7 = (pmVar5->Name).len;
    pmVar4[6] = (main_poolSizeChoice)(pmVar5->Name).str;
    pmVar4[7] = mVar7;
    sVar8 = sVar8 + -1;
    pmVar2 = pmVar4 + 8;
    pmVar3 = (main_TunConfig *)&pmVar5->LocalIP;
  } while (sVar8 != 0);
  mVar7 = (pmVar5->LocalIP).len;
  pmVar4[8] = (main_poolSizeChoice)(pmVar5->LocalIP).str;
  pmVar4[9] = mVar7;
  puVar1 = (pmVar5->PeerIP).str;
  pmVar4[9] = (pmVar5->LocalIP).len;
  pmVar4[10] = (main_poolSizeChoice)puVar1;
  c_00._16_16_ = in_stack_ffffffffffffff08;
  c_00.Connections = (main_poolSizeChoice)in_stack_fffffffffffffef8.tab;
  c_00.BulkCarriers = (main_bulkCarrierChoice)in_stack_fffffffffffffef8.data;
  c_00.PriorityQueueAgeMS = in_stack_ffffffffffffff18;
  c_00._40_16_ = in_stack_ffffffffffffff20;
  c_00.Name.len = in_stack_ffffffffffffff30._0_8_;
  c_00.LocalIP.str = (uint8 *)in_stack_ffffffffffffff30._8_8_;
  c_00.LocalIP.len = in_stack_ffffffffffffff30._16_8_;
  c_00.PeerIP.str = (uint8 *)in_stack_ffffffffffffff30._24_8_;
  c_00.PeerIP.len = in_stack_ffffffffffffff30._32_8_;
  c_00.MTU = in_stack_ffffffffffffff30._40_8_;
  c_00.BatchBytes = in_stack_ffffffffffffff30._48_8_;
  c_00.ShapeMbps = (float64)in_stack_ffffffffffffff30._56_8_;
  c_00.LocalSources.array = (string *)in_stack_ffffffffffffff30._64_8_;
  c_00.LocalSources.len = in_stack_ffffffffffffff30._72_8_;
  c_00.LocalSources.cap = in_stack_ffffffffffffff30._80_8_;
  c_00.PeerDestinations.array = (string *)in_stack_ffffffffffffff30._88_8_;
  c_00.PeerDestinations.len = in_stack_ffffffffffffff30._96_8_;
  c_00.PeerDestinations.cap = in_stack_ffffffffffffff30._104_8_;
  c_00.PeerSources.array = (string *)in_stack_ffffffffffffff30._112_8_;
  c_00.PeerSources.len = in_stack_ffffffffffffff30._120_8_;
  c_00.PeerSources.cap = in_stack_ffffffffffffff30._128_8_;
  c_00.LocalDestinations.array = (string *)in_stack_ffffffffffffff30._136_8_;
  c_00.LocalDestinations.len = in_stack_ffffffffffffff30._144_8_;
  c_00.LocalDestinations.cap = in_stack_ffffffffffffff30._152_8_;
  ~r0_00.len = ready_len;
  ~r0_00.array = (uint8 *)uStack_30;
  ~r0_00.cap = hello_len;
  ~r1_00.len = local_10;
  ~r1_00.array = ready_ptr;
  ~r1_00.cap = unaff_RBP;
  main_TunConfig_greeting(c_00,0,~r0_00,~r1_00);
  runtime_makeslice((internal_abi_Type *)&DAT_00a8a798,extraout_RBX + 1,extraout_RBX + 1,~r0_01);
  buf.cap = in_stack_ffffffffffffff18;
  buf.array = (uint8 *)in_stack_ffffffffffffff08.tab;
  buf.len = (int)in_stack_ffffffffffffff08.data;
  io_ReadAtLeast(in_stack_fffffffffffffef8,buf,~r0,in_RBX,in_stack_ffffffffffffff20);
                    /* Unresolved local var: error err@[???] */
  if (extraout_RBX_00 != 0) {
    return;
  }
  runtime_memequal();
  ~r0_02 = extraout_RDI;
  if (extraout_AL != '\0') {
    mVar7 = c.Connections;
    if (c.Connections < 1) {
      mVar6 = c.BulkCarriers;
      if (c.BulkCarriers == 0) {
        mVar6 = 1;
      }
      mVar7 = mVar6 + 1;
    }
    ~r0_02 = extraout_RAX;
    if ((int)(uint)*(byte *)((int)extraout_RAX + extraout_RBX) < mVar7) {
      return;
    }
  }
  runtime_mallocgcSmallScanNoHeaderSC2(0x10,(internal_abi_Type *)&DAT_00a95380,true,~r0_02);
  extraout_RAX_00[1] = 0x12;
  *extraout_RAX_00 =
       "invalid pool HELLOcarrier_sent_bytesinvalid shape ratepage exceeds boundactive_connectionscannot be negativereflect.Value.Uint: day out of rangeTime.MarshalJSON: Time.MarshalText: unknown time zone value out of rangeflag %q contains =flag redefined: %sserver misbehavinginvalid IP address/etc/nsswitch.confinvalid criteria: Proxy-Authenticate404 page not foundconnection refusedTemporary RedirectPermanent RedirectMethod Not AllowedExpectation Failedbad Content-Lengthinput/output errorno child processesfile name too longno locks availableidentifier removedmultihop attemptedRFS specific errorstreams pipe erroroperation canceledsegmentation faultunable to parse IPnetip.ParsePrefix(context.Backgroundadaptivestackstartdontfreezetheworldtraceadvanceperiodtracebackancestorsgarbage collectionsync.RWMutex.RLockGC worker (active)stopping the worldwait until GC endssystem page size (  but memory size /gc/pauses:seconds because dotdotdotruntime: npages = invalid skip valueruntime: range = {runtime: released=index out of rangeruntime:   gp: gp=runtime: getg:  g=forEachP: not done in async preempt\ninstruction bytes:mp.gsignal stack [bad manualFreeListruntime: textAddr  frames elided...\n, locked to thread, synctest bubble bufio: buffer fullunexpected messageexport restrictionat start of stringafter object valuein numeric literalreflect.Value.Elemreflect.Value.Typereflect: Zero(nil)298023223876953125RCodeServerFailureuse of closed fileinvalid character invalid IP-literalapplication/x-gzipFLOW_CONTROL_ERRORframe_goaway_shortUNKNOWN_SETTING_%dconnection is idleunexpected type %Ttrailers_not_endedtrailers_too_large/cpu.cfs_quota_us"
  ;
  return;
}


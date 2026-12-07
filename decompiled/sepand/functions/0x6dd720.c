// rea decompile_all
// name: main.(*Router).outboundSlot
// address: 0x6dd720
// body: available
// range: 0x6dd720-0x6dd8c4 inclusive
// non_contiguous: false
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


void main___Router__outboundSlot
               (main_Router *r,__uint8 packet,___3_uint64 epoch,int ~r0,string ~r1,bool ~r2)

{
  main_Router *extraout_RAX;
  undefined7 in_register_00000009;
  uint ~r0_00;
  uint extraout_RCX;
  int extraout_RBX;
  undefined1 *unaff_RBP;
  undefined1 *puVar1;
  undefined8 in_RSI;
  undefined8 extraout_RSI;
  undefined8 in_RDI;
  undefined8 extraout_RDI;
  undefined8 in_R8;
  undefined8 extraout_R8;
  undefined8 in_R9;
  undefined8 extraout_R9;
  int unaff_R14;
  
  ~r0_00 = CONCAT71(in_register_00000009,~r2);
  do {
    puVar1 = unaff_RBP;
    if (*(undefined1 **)(unaff_R14 + 0x10) < (undefined1 *)((int)register0x00000020 + -0x10)) {
      puVar1 = (undefined1 *)((int)register0x00000020 + -8);
      *(undefined1 **)((int)register0x00000020 + -8) = unaff_RBP;
      *(int *)((int)register0x00000020 + 0x10) = ~r0;
      *(undefined8 *)((int)register0x00000020 + 0x28) = in_RSI;
      if (0 < r->poolCount) {
                    /* Unresolved local var: string key@[???] */
        *(undefined8 *)((int)register0x00000020 + -0x98) = 0x6dd85f;
        main_poolFlow(*(__uint8 *)((int)register0x00000020 + -0x90),~r0,~r0_00,
                      *(string *)((int)register0x00000020 + -0x78));
        return;
      }
      if (r->bulkCarriers != 1) {
        *(main_Router **)((int)register0x00000020 + 8) = r;
        *(int *)((int)register0x00000020 + 0x10) = ~r0;
        *(undefined8 *)((int)register0x00000020 + 0x20) = in_RDI;
        *(uint *)((int)register0x00000020 + 0x18) = ~r0_00;
        *(code **)((int)register0x00000020 + -0x38) = main___Router__outboundSlot_func1;
        *(main_Router **)((int)register0x00000020 + -0x30) = r;
        *(undefined8 *)((int)register0x00000020 + -0x20) = in_R8;
        *(undefined8 *)((int)register0x00000020 + -0x18) = in_R9;
        *(undefined8 *)((int)register0x00000020 + -0x28) = in_RSI;
        *(undefined8 *)((int)register0x00000020 + -0x98) = 0x6dd7db;
        time_Now(*(time_Time *)((int)register0x00000020 + -0x90));
        *(undefined1 **)((int)register0x00000020 + -0x10) =
             (undefined1 *)((int)register0x00000020 + -0x38);
        *(undefined1 **)((int)register0x00000020 + -0x90) =
             (undefined1 *)((int)register0x00000020 + -0x10);
        *(undefined8 *)((int)register0x00000020 + -0x88) = 1;
        *(undefined8 *)((int)register0x00000020 + -0x80) = 1;
        *(undefined8 *)((int)register0x00000020 + -0x98) = 0x6dd845;
        main___carrierClassifier__classify
                  ((main_carrierClassifier *)(*(int *)((int)register0x00000020 + 8) + 0x278),
                   *(__uint8 *)((int)register0x00000020 + -0x90),
                   *(int *)((int)register0x00000020 + 0x10),
                   *(time_Time *)((int)register0x00000020 + -0x78),
                   *(__func_int__bool *)((int)register0x00000020 + -0x60),
                   *(int *)((int)register0x00000020 + 0x18),
                   *(string *)((int)register0x00000020 + -0x48),
                   SUB81(*(undefined8 *)((int)register0x00000020 + 0x20),0));
        return;
      }
      if (9 < ~r0_00) {
        return;
      }
      *(undefined8 *)((int)register0x00000020 + -0x98) = 0x6dd874;
      runtime_panicBounds();
      register0x00000020 = (BADSPACEBASE *)((int)register0x00000020 + -0x90);
      r = extraout_RAX;
      ~r0_00 = extraout_RCX;
      ~r0 = extraout_RBX;
      in_RSI = extraout_RSI;
      in_RDI = extraout_RDI;
      in_R8 = extraout_R8;
      in_R9 = extraout_R9;
    }
    *(main_Router **)((int)register0x00000020 + 8) = r;
    *(int *)((int)register0x00000020 + 0x10) = ~r0;
    *(uint *)((int)register0x00000020 + 0x18) = ~r0_00;
    *(undefined8 *)((int)register0x00000020 + 0x20) = in_RDI;
    *(undefined8 *)((int)register0x00000020 + 0x28) = in_RSI;
    *(undefined8 *)((int)register0x00000020 + 0x30) = in_R8;
    *(undefined8 *)((int)register0x00000020 + 0x38) = in_R9;
    *(undefined8 *)((int)register0x00000020 + -8) = 0x6dd89d;
    runtime_morestack_noctxt();
    r = *(main_Router **)((int)register0x00000020 + 8);
    ~r0 = *(int *)((int)register0x00000020 + 0x10);
    ~r0_00 = *(uint *)((int)register0x00000020 + 0x18);
    in_RDI = *(undefined8 *)((int)register0x00000020 + 0x20);
    in_RSI = *(undefined8 *)((int)register0x00000020 + 0x28);
    in_R8 = *(undefined8 *)((int)register0x00000020 + 0x30);
    in_R9 = *(undefined8 *)((int)register0x00000020 + 0x38);
    unaff_RBP = puVar1;
  } while( true );
}

